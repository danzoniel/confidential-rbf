import { useCallback, useEffect, useState } from 'react';
import { bytesToHex, getAddress } from 'viem';
import { useAccount, useSignTypedData } from 'wagmi';
import {
  createInstance,
  initSDK,
  type FhevmInstance,
  type FhevmInstanceConfig,
} from '@zama-fhe/relayer-sdk/web';
import { BSC_TESTNET_RPC_URL } from '../config/wagmi';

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
  const { signTypedDataAsync } = useSignTypedData();

  const [isReady, setIsReady] = useState(Boolean(singletonInstance));
  const [isInitializing, setIsInitializing] = useState(!singletonInstance);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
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

      const instance = await ensureReadyInstance();
      const checksummedContract = getAddress(contractAddress);
      const checksummedUser = getAddress(userAddress);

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
    [ensureReadyInstance],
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

      const instance = await ensureReadyInstance();
      const checksummedContract = getAddress(contractAddress);
      const checksummedUser = getAddress(address);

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
    [address, ensureReadyInstance, signTypedDataAsync],
  );

  return {
    isReady,
    isInitializing,
    error,
    encryptAmount,
    decryptUserHandles,
  };
}
