import { realpathSync } from 'node:fs';
import http, { type IncomingMessage, type ServerResponse } from 'node:http';
import { fileURLToPath } from 'node:url';
import { createInstance, type FhevmInstanceConfig } from '@zama-fhe/relayer-sdk/node';
import { getAddress, isAddress } from 'ethers';

const UINT64_MAX = 0xffffffffffffffffn;
const MAX_BODY_BYTES = 64 * 1024;

// Zama Protocol defaults for BNB Smart Chain (BSC) Testnet (Chain ID 97).
const BSC_TESTNET_DEFAULTS = {
  chainId: 97,
  gatewayChainId: 10901,
  rpcUrl: 'https://data-seed-prebsc-1-s1.binance.org:8545',
  relayerUrl: 'https://relayer.testnet.zama.org',
  aclContractAddress: '0x9Adac873Ae2f737AF011f0778305Cff0B220ac36',
  kmsContractAddress: '0x1F7CAD0c05fDED5F988683AdfDB4F242b310cdcB',
  inputVerifierContractAddress: '0xDd378841F0125656b97818d9d371e1027Df4c424',
  verifyingContractAddressDecryption: '0x5D8BD78e2ea6bbE41f26dFe9fdaEAa349e077478',
  verifyingContractAddressInputVerification: '0x483b9dE06E4E4C7D35CCf5837A1668487406D955',
} as const;

export interface EncryptedInputBuilder {
  add64(value: number | bigint): {
    encrypt(): Promise<{
      handles: Uint8Array[];
      inputProof: Uint8Array;
    }>;
  };
}

export interface Encryptor {
  createEncryptedInput(contractAddress: string, userAddress: string): EncryptedInputBuilder;
}

export interface Logger {
  info?: (...args: unknown[]) => void;
  error?: (...args: unknown[]) => void;
}

export interface CreateAppOptions {
  getEncryptor: () => Promise<Encryptor>;
  logger?: Logger;
}

export interface EncryptResult {
  handle: string;
  inputProof: string;
}

class ValidationError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'ValidationError';
  }
}

function parsePositiveIntEnv(raw: string | undefined, fallback: number, name: string): number {
  if (raw === undefined || raw === '') {
    return fallback;
  }
  const parsed = Number(raw);
  if (!Number.isInteger(parsed) || parsed <= 0) {
    throw new Error(`Invalid ${name}: expected a positive integer`);
  }
  return parsed;
}

export function buildFhevmConfig(env: NodeJS.ProcessEnv = process.env): FhevmInstanceConfig {
  return {
    chainId: parsePositiveIntEnv(env.CHAIN_ID, BSC_TESTNET_DEFAULTS.chainId, 'CHAIN_ID'),
    gatewayChainId: parsePositiveIntEnv(
      env.GATEWAY_CHAIN_ID,
      BSC_TESTNET_DEFAULTS.gatewayChainId,
      'GATEWAY_CHAIN_ID',
    ),
    network: env.RPC_URL || BSC_TESTNET_DEFAULTS.rpcUrl,
    relayerUrl: env.RELAYER_URL || BSC_TESTNET_DEFAULTS.relayerUrl,
    aclContractAddress: env.ACL_CONTRACT_ADDRESS || BSC_TESTNET_DEFAULTS.aclContractAddress,
    kmsContractAddress: env.KMS_CONTRACT_ADDRESS || BSC_TESTNET_DEFAULTS.kmsContractAddress,
    inputVerifierContractAddress:
      env.INPUT_VERIFIER_CONTRACT_ADDRESS || BSC_TESTNET_DEFAULTS.inputVerifierContractAddress,
    verifyingContractAddressDecryption:
      env.VERIFYING_CONTRACT_ADDRESS_DECRYPTION ||
      BSC_TESTNET_DEFAULTS.verifyingContractAddressDecryption,
    verifyingContractAddressInputVerification:
      env.VERIFYING_CONTRACT_ADDRESS_INPUT_VERIFICATION ||
      BSC_TESTNET_DEFAULTS.verifyingContractAddressInputVerification,
  };
}

function toHex(bytes: Uint8Array): string {
  return `0x${Buffer.from(bytes).toString('hex')}`;
}

function parseChecksummedAddress(value: unknown, fieldName: string): string {
  if (typeof value !== 'string' || !isAddress(value)) {
    throw new ValidationError(`Invalid ${fieldName}: expected a valid EVM address`);
  }
  return getAddress(value);
}

function parseUint64Amount(value: unknown): bigint {
  if (typeof value !== 'string' || !/^\d+$/.test(value)) {
    throw new ValidationError('Invalid amount: expected a non-negative integer string');
  }
  const parsed = BigInt(value);
  if (parsed > UINT64_MAX) {
    throw new ValidationError('Invalid amount: exceeds uint64 maximum');
  }
  return parsed;
}

export async function encryptUint64(
  encryptor: Encryptor,
  contractAddress: string,
  userAddress: string,
  amount: bigint,
): Promise<EncryptResult> {
  if (amount < 0n || amount > UINT64_MAX) {
    throw new ValidationError('Invalid amount: out of uint64 range');
  }
  const checksummedContract = parseChecksummedAddress(contractAddress, 'contractAddress');
  const checksummedUser = parseChecksummedAddress(userAddress, 'userAddress');

  const encrypted = await encryptor
    .createEncryptedInput(checksummedContract, checksummedUser)
    .add64(amount)
    .encrypt();

  if (!encrypted.handles || encrypted.handles.length === 0) {
    throw new Error('Relayer SDK returned no ciphertext handle');
  }

  return {
    handle: toHex(encrypted.handles[0]),
    inputProof: toHex(encrypted.inputProof),
  };
}

function sendJson(res: ServerResponse, statusCode: number, payload: unknown): void {
  const body = JSON.stringify(payload);
  res.writeHead(statusCode, {
    'content-type': 'application/json; charset=utf-8',
    'content-length': Buffer.byteLength(body),
  });
  res.end(body);
}

async function readJsonBody(req: IncomingMessage): Promise<Record<string, unknown>> {
  const chunks: Buffer[] = [];
  let totalBytes = 0;

  for await (const chunk of req) {
    const buf = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk);
    totalBytes += buf.length;
    if (totalBytes > MAX_BODY_BYTES) {
      throw new ValidationError('Request body too large');
    }
    chunks.push(buf);
  }

  const raw = Buffer.concat(chunks).toString('utf8');
  let parsed: unknown;
  try {
    parsed = JSON.parse(raw);
  } catch {
    throw new ValidationError('Malformed JSON body');
  }

  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new ValidationError('Request body must be a JSON object');
  }
  return parsed as Record<string, unknown>;
}

export function createApp({ getEncryptor, logger = console }: CreateAppOptions): http.Server {
  return http.createServer(async (req, res) => {
    const urlPath = (req.url ?? '/').split('?')[0];

    if (urlPath === '/health') {
      if (req.method !== 'GET') {
        sendJson(res, 405, { error: 'Method not allowed' });
        return;
      }
      sendJson(res, 200, { ok: true });
      return;
    }

    if (urlPath === '/encrypt') {
      if (req.method !== 'POST') {
        sendJson(res, 405, { error: 'Method not allowed' });
        return;
      }

      try {
        const body = await readJsonBody(req);
        const contractAddress = parseChecksummedAddress(body.contractAddress, 'contractAddress');
        const userAddress = parseChecksummedAddress(body.userAddress, 'userAddress');
        const amount = parseUint64Amount(body.amount);

        const encryptor = await getEncryptor();
        const result = await encryptUint64(encryptor, contractAddress, userAddress, amount);
        sendJson(res, 200, result);
      } catch (err) {
        if (err instanceof ValidationError) {
          sendJson(res, 400, { error: err.message });
          return;
        }
        const message = err instanceof Error ? err.message : 'unknown error';
        logger.error?.(`[fhe-sidecar] encryption failed: ${message}`);
        sendJson(res, 500, { error: 'Encryption failed' });
      }
      return;
    }

    sendJson(res, 404, { error: 'Not found' });
  });
}

function createCachedEncryptorGetter(config: FhevmInstanceConfig): () => Promise<Encryptor> {
  let instancePromise: Promise<Encryptor> | null = null;

  return () => {
    if (!instancePromise) {
      // Clear cached promise on failure so subsequent requests can retry initialization.
      instancePromise = createInstance(config).catch((err) => {
        instancePromise = null;
        throw err;
      });
    }
    return instancePromise;
  };
}

function isMainModule(): boolean {
  const entry = process.argv[1];
  if (!entry) {
    return false;
  }
  try {
    return realpathSync(entry) === realpathSync(fileURLToPath(import.meta.url));
  } catch {
    return false;
  }
}

if (isMainModule()) {
  const port = parsePositiveIntEnv(process.env.SIDECAR_PORT, 8081, 'SIDECAR_PORT');
  const host = process.env.SIDECAR_HOST || '127.0.0.1';
  const fhevmConfig = buildFhevmConfig(process.env);
  const getEncryptor = createCachedEncryptorGetter(fhevmConfig);
  const server = createApp({ getEncryptor });

  server.listen(port, host, () => {
    console.info(
      `[fhe-sidecar] listening on http://${host}:${port} (chainId=${fhevmConfig.chainId}, relayer=${fhevmConfig.relayerUrl})`,
    );
  });

  const shutdown = () => {
    server.close(() => process.exit(0));
  };
  process.on('SIGINT', shutdown);
  process.on('SIGTERM', shutdown);
}
