import { useCallback, useEffect, useState } from 'react';
import { bytesToHex, encodeFunctionData, getAddress, parseAbi } from 'viem';
import { useAccount, usePublicClient, useSignTypedData } from 'wagmi';
import {
  createInstance,
  initSDK,
  type FhevmInstance,
  type FhevmInstanceConfig,
} from '@zama-fhe/relayer-sdk/web';
import { ANVIL_RPC_URL, BSC_TESTNET_RPC_URL, IS_ANVIL_MODE } from '../config/wagmi';

const LOCAL_ACL_ADDR = '0x50157CFfD6bBFA2DECe204a89ec419c23ef5755D' as const;
const LOCAL_EXECUTOR_ADDR = '0xe3a9105a3a932253A70F126eb1E3b589C643dD24' as const;
const ANVIL_DEV_SIGNER = '0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266' as const;

const MOCK_EXECUTOR_ABI = parseAbi([
  'function createEncryptedInput(uint64 value, address user, address targetContract) external returns (bytes32 handle, bytes memory proof)',
  'function decryptRawForTest(bytes32 handle) external view returns (uint256)',
]);

const MOCK_ACL_ABI = parseAbi([
  'function isAllowed(bytes32 handle, address account) external view returns (bool)',
]);

const UINT64_MAX = 0xffffffffffffffffn;
const ZERO_HANDLE_RE = /^0x0{64}$/i;

export const ZAMA_BSC_TESTNET_CONFIG = {
  chainId: 97,
  gatewayChainId: 10901,
  relayerUrl:
    import.meta.env.VITE_RELAYER_URL || 'https://relayer.testnet.zama.org',
  aclContractAddress: '0x9Adac873Ae2f737AF011f0778305Cff0B220ac36',
  kmsContractAddress: '0x1F7CAD0c05fDED5F988683AdfDB4F242b310cdcB',
  inputVerifierContractAddress: '0xDd378841F0125656b97818d9d371e1027Df4c424',
  verifyingContractAddressDecryption:
    '0x5D8BD78e2ea6bbE41f26dFe9fdaEAa349e077478',
  verifyingContractAddressInputVerification:
    '0x483b9dE06E4E4C7D35CCf5837A1668487406D955',
} as const;

let singletonInstance: FhevmInstance | null = null;
let singletonInitPromise: Promise<FhevmInstance> | null = null;

async function getOrInitFhevmInstance(): Promise<FhevmInstance> {
  if (singletonInstance) {
    return singletonInstance;
  }
  if (!singletonInitPromise) {
    singletonInitPromise = (async () => {
      await initSDK();
      const config: FhevmInstanceConfig = {
        ...ZAMA_BSC_TESTNET_CONFIG,
        network: BSC_TESTNET_RPC_URL,
      };
      const instance = await createInstance(config);
      singletonInstance = instance;
      return instance;
    })().catch((err) => {
      singletonInitPromise = null;
      throw err;
    });
  }
  return singletonInitPromise;
}

export interface EncryptedAmountResult {
  handle: `0x${string}`;
  inputProof: `0x${string}`;
}

export type DecryptedHandleMap = Record<`0x${string}`, bigint | boolean | `0x${string}`>;

export interface UseFhevmResult {
  isReady: boolean;
  isInitializing: boolean;
  error: string | null;
  encryptAmount: (
    contractAddress: `0x${string}`,
    userAddress: `0x${string}`,
    amount: bigint,
  ) => Promise<EncryptedAmountResult>;
  decryptUserHandles: (
    contractAddress: `0x${string}`,
    handles: readonly `0x${string}`[],
  ) => Promise<DecryptedHandleMap>;
}

export function useFhevm(): UseFhevmResult {
  const { address } = useAccount();
  const publicClient = usePublicClient();
  const { signTypedDataAsync } = useSignTypedData();

  const [isReady, setIsReady] = useState(IS_ANVIL_MODE || Boolean(singletonInstance));
  const [isInitializing, setIsInitializing] = useState(
    !IS_ANVIL_MODE && !singletonInstance,
  );
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (IS_ANVIL_MODE) {
      setIsReady(true);
      setIsInitializing(false);
      setError(null);
      return;
    }

    let cancelled = false;

    if (singletonInstance) {
      setIsReady(true);
      setIsInitializing(false);
      setError(null);
      return;
    }

    setIsInitializing(true);
    setError(null);

    getOrInitFhevmInstance()
      .then(() => {
        if (!cancelled) {
          setIsReady(true);
          setError(null);
        }
      })
      .catch((err: unknown) => {
        if (!cancelled) {
          const message =
            err instanceof Error
              ? err.message
              : 'Failed to initialize Zama fhEVM Relayer SDK';
          setError(message);
          setIsReady(false);
        }
      })
      .finally(() => {
        if (!cancelled) {
          setIsInitializing(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  const ensureReadyInstance = useCallback(async (): Promise<FhevmInstance> => {
    if (singletonInstance) {
      return singletonInstance;
    }
    setIsInitializing(true);
    setError(null);
    try {
      const instance = await getOrInitFhevmInstance();
      setIsReady(true);
      return instance;
    } catch (err: unknown) {
      const message =
        err instanceof Error
          ? err.message
          : 'Failed to initialize Zama fhEVM Relayer SDK';
      setError(message);
      setIsReady(false);
      throw err;
    } finally {
      setIsInitializing(false);
    }
  }, []);

  const encryptAmount = useCallback(
    async (
      contractAddress: `0x${string}`,
      userAddress: `0x${string}`,
      amount: bigint,
    ): Promise<EncryptedAmountResult> => {
      if (amount < 0n || amount > UINT64_MAX) {
        throw new Error('Amount must fit within uint64 range (0 to 2^64 - 1).');
      }

      const checksummedContract = getAddress(contractAddress);
      const checksummedUser = getAddress(userAddress);

      if (IS_ANVIL_MODE) {
        if (!publicClient) {
          throw new Error('Public client unavailable for local Anvil encryption.');
        }
        const sim = await publicClient.simulateContract({
          account: ANVIL_DEV_SIGNER,
          address: LOCAL_EXECUTOR_ADDR,
          abi: MOCK_EXECUTOR_ABI,
          functionName: 'createEncryptedInput',
          args: [amount, checksummedUser, checksummedContract],
        });
        const [handle, inputProof] = sim.result;
        const calldata = encodeFunctionData({
          abi: MOCK_EXECUTOR_ABI,
          functionName: 'createEncryptedInput',
          args: [amount, checksummedUser, checksummedContract],
        });
        const rpcRes = await fetch(ANVIL_RPC_URL, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            jsonrpc: '2.0',
            id: 1,
            method: 'eth_sendTransaction',
            params: [{ from: ANVIL_DEV_SIGNER, to: LOCAL_EXECUTOR_ADDR, data: calldata }],
          }),
        });
        const rpcJson = (await rpcRes.json()) as { result?: `0x${string}`; error?: { message: string } };
        if (!rpcJson.result) {
          throw new Error(rpcJson.error?.message || 'Anvil mock encryption tx failed.');
        }
        await publicClient.waitForTransactionReceipt({ hash: rpcJson.result });
        return { handle, inputProof };
      }

      const instance = await ensureReadyInstance();

      const encrypted = await instance
        .createEncryptedInput(checksummedContract, checksummedUser)
        .add64(amount)
        .encrypt();

      if (!encrypted.handles || encrypted.handles.length === 0) {
        throw new Error('Zama Relayer SDK returned no encrypted handle.');
      }

      return {
        handle: bytesToHex(encrypted.handles[0]),
        inputProof: bytesToHex(encrypted.inputProof),
      };
    },
    [ensureReadyInstance, publicClient],
  );

  const decryptUserHandles = useCallback(
    async (
      contractAddress: `0x${string}`,
      handles: readonly `0x${string}`[],
    ): Promise<DecryptedHandleMap> => {
      if (!address) {
        throw new Error('Connect your wallet before decrypting confidential values.');
      }

      const results: DecryptedHandleMap = {};
      const uniqueNonZeroHandles: `0x${string}`[] = [];
      const seen = new Set<string>();

      for (const handle of handles) {
        if (!handle || ZERO_HANDLE_RE.test(handle)) {
          if (handle) {
            results[handle] = 0n;
          }
          continue;
        }
        const key = handle.toLowerCase();
        if (!seen.has(key)) {
          seen.add(key);
          uniqueNonZeroHandles.push(handle);
        }
      }

      if (uniqueNonZeroHandles.length === 0) {
        return results;
      }

      const checksummedContract = getAddress(contractAddress);
      const checksummedUser = getAddress(address);

      if (IS_ANVIL_MODE) {
        if (!publicClient) {
          throw new Error('Public client unavailable for local Anvil decryption.');
        }
        const startTimestamp = BigInt(Math.floor(Date.now() / 1000));
        await signTypedDataAsync({
          domain: {
            name: 'ConfidentialRBF Local Dev',
            version: '1',
            chainId: 31337,
            verifyingContract: checksummedContract,
          },
          types: {
            UserDecryptRequest: [
              { name: 'user', type: 'address' },
              { name: 'contractAddress', type: 'address' },
              { name: 'timestamp', type: 'uint256' },
            ],
          },
          primaryType: 'UserDecryptRequest',
          message: {
            user: checksummedUser,
            contractAddress: checksummedContract,
            timestamp: startTimestamp,
          },
        });

        for (const handle of uniqueNonZeroHandles) {
          const allowed = await publicClient.readContract({
            address: LOCAL_ACL_ADDR,
            abi: MOCK_ACL_ABI,
            functionName: 'isAllowed',
            args: [handle, checksummedUser],
          });
          if (!allowed) {
            throw new Error(`ACL denied: ${checksummedUser} is not allowed to decrypt handle ${handle.slice(0, 10)}...`);
          }
          const rawVal = await publicClient.readContract({
            address: LOCAL_EXECUTOR_ADDR,
            abi: MOCK_EXECUTOR_ABI,
            functionName: 'decryptRawForTest',
            args: [handle],
          });
          results[handle] = BigInt.asUintN(64, rawVal);
        }
        return results;
      }

      const instance = await ensureReadyInstance();

      const keypair = instance.generateKeypair();
      const startTimestamp = Math.floor(Date.now() / 1000);
      const durationDays = 1;
      const eip712 = instance.createEIP712(
        keypair.publicKey,
        [checksummedContract],
        startTimestamp,
        durationDays,
      );

      const signature = await signTypedDataAsync({
        domain: {
          name: eip712.domain.name,
          version: eip712.domain.version,
          chainId: Number(eip712.domain.chainId),
          verifyingContract: eip712.domain.verifyingContract,
        },
        types: {
          UserDecryptRequestVerification:
            eip712.types.UserDecryptRequestVerification,
        },
        primaryType: eip712.primaryType,
        message: {
          publicKey: eip712.message.publicKey,
          contractAddresses: [...eip712.message.contractAddresses],
          startTimestamp: BigInt(eip712.message.startTimestamp),
          durationDays: BigInt(eip712.message.durationDays),
          extraData: eip712.message.extraData,
        },
      });

      const decrypted = await instance.userDecrypt(
        uniqueNonZeroHandles.map((handle) => ({
          handle,
          contractAddress: checksummedContract,
        })),
        keypair.privateKey,
        keypair.publicKey,
        signature,
        [checksummedContract],
        checksummedUser,
        startTimestamp,
        durationDays,
      );

      const normalized = new Map<string, bigint | boolean | `0x${string}`>();
      for (const [key, value] of Object.entries(decrypted)) {
        normalized.set(key.toLowerCase(), value);
      }

      for (const handle of uniqueNonZeroHandles) {
        const value =
          decrypted[handle] ?? normalized.get(handle.toLowerCase());
        if (value !== undefined) {
          results[handle] = value;
        }
      }

      return results;
    },
    [address, ensureReadyInstance, publicClient, signTypedDataAsync],
  );

  return {
    isReady,
    isInitializing,
    error,
    encryptAmount,
    decryptUserHandles,
  };
}
