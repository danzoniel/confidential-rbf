import assert from 'node:assert/strict';
import type { AddressInfo } from 'node:net';
import test from 'node:test';

import {
  buildFhevmConfig,
  createApp,
  encryptUint64,
  type Encryptor,
} from './index.js';

const VALID_CONTRACT = '0x1111111111111111111111111111111111111111';
const VALID_USER = '0x2222222222222222222222222222222222222222';
const LOWERCASE_MIXED = '0xAbCdEf1234567890AbCdEf1234567890aBcDeF12'.toLowerCase();

function createMockEncryptor(opts?: {
  onCreate?: (contractAddress: string, userAddress: string) => void;
  onAdd64?: (value: number | bigint) => void;
  handleBytes?: Uint8Array;
  proofBytes?: Uint8Array;
  error?: Error;
}): Encryptor {
  const handleBytes = opts?.handleBytes ?? new Uint8Array(32).fill(0xab);
  const proofBytes = opts?.proofBytes ?? new Uint8Array([0xde, 0xad, 0xbe, 0xef]);

  return {
    createEncryptedInput(contractAddress: string, userAddress: string) {
      opts?.onCreate?.(contractAddress, userAddress);
      return {
        add64(value: number | bigint) {
          opts?.onAdd64?.(value);
          return {
            async encrypt() {
              if (opts?.error) {
                throw opts.error;
              }
              return {
                handles: [handleBytes],
                inputProof: proofBytes,
              };
            },
          };
        },
      };
    },
  };
}

async function withServer(
  encryptor: Encryptor | (() => Promise<Encryptor>),
  fn: (baseUrl: string) => Promise<void>,
  logger?: { info?: (...args: unknown[]) => void; error?: (...args: unknown[]) => void },
): Promise<void> {
  const getEncryptor =
    typeof encryptor === 'function' ? encryptor : async () => encryptor;
  const server = createApp({ getEncryptor, logger });

  await new Promise<void>((resolve) => {
    server.listen(0, '127.0.0.1', () => resolve());
  });

  try {
    const address = server.address() as AddressInfo;
    await fn(`http://127.0.0.1:${address.port}`);
  } finally {
    await new Promise<void>((resolve, reject) => {
      server.close((err) => (err ? reject(err) : resolve()));
    });
  }
}

test('buildFhevmConfig defaults to BSC Testnet (chainId 97) and allows env overrides', () => {
  const defaultCfg = buildFhevmConfig({});
  assert.equal(defaultCfg.chainId, 97);
  assert.equal(defaultCfg.gatewayChainId, 10901);
  assert.equal(defaultCfg.relayerUrl, 'https://relayer.testnet.zama.org');
  assert.equal(
    defaultCfg.aclContractAddress,
    '0x9Adac873Ae2f737AF011f0778305Cff0B220ac36',
  );
  assert.equal(
    defaultCfg.kmsContractAddress,
    '0x1F7CAD0c05fDED5F988683AdfDB4F242b310cdcB',
  );
  assert.equal(
    defaultCfg.inputVerifierContractAddress,
    '0xDd378841F0125656b97818d9d371e1027Df4c424',
  );

  const overrideCfg = buildFhevmConfig({
    CHAIN_ID: '97',
    RPC_URL: 'https://bsc-testnet.example.org',
    RELAYER_URL: 'https://relayer.example.org',
    GATEWAY_CHAIN_ID: '10902',
  });
  assert.equal(overrideCfg.chainId, 97);
  assert.equal(overrideCfg.network, 'https://bsc-testnet.example.org');
  assert.equal(overrideCfg.relayerUrl, 'https://relayer.example.org');
  assert.equal(overrideCfg.gatewayChainId, 10902);
});

test('GET /health returns 200 { ok: true }', async () => {
  await withServer(createMockEncryptor(), async (baseUrl) => {
    const res = await fetch(`${baseUrl}/health`);
    assert.equal(res.status, 200);
    assert.deepEqual(await res.json(), { ok: true });
  });
});

test('POST /encrypt returns 200 { handle, inputProof } and checksums addresses', async () => {
  let capturedContract = '';
  let capturedUser = '';
  let capturedAmount: number | bigint | undefined;

  const mock = createMockEncryptor({
    onCreate(contractAddress, userAddress) {
      capturedContract = contractAddress;
      capturedUser = userAddress;
    },
    onAdd64(value) {
      capturedAmount = value;
    },
    handleBytes: new Uint8Array(32).fill(0x12),
    proofBytes: new Uint8Array([0xca, 0xfe, 0xba, 0xbe]),
  });

  await withServer(mock, async (baseUrl) => {
    const res = await fetch(`${baseUrl}/encrypt`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({
        contractAddress: LOWERCASE_MIXED,
        userAddress: VALID_USER,
        amount: '1500000000',
      }),
    });

    assert.equal(res.status, 200);
    const body = (await res.json()) as { handle: string; inputProof: string };
    assert.equal(body.handle, `0x${'12'.repeat(32)}`);
    assert.equal(body.inputProof, '0xcafebabe');
    assert.equal(capturedContract, '0xabCDEF1234567890ABcDEF1234567890aBCDeF12');
    assert.equal(capturedUser, VALID_USER);
    assert.equal(capturedAmount, 1500000000n);
  });
});

test('POST /encrypt accepts 0 and max uint64 amounts', async () => {
  await withServer(createMockEncryptor(), async (baseUrl) => {
    for (const amount of ['0', '18446744073709551615']) {
      const res = await fetch(`${baseUrl}/encrypt`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({
          contractAddress: VALID_CONTRACT,
          userAddress: VALID_USER,
          amount,
        }),
      });
      assert.equal(res.status, 200);
    }
  });
});

test('POST /encrypt returns 400 for invalid addresses, bad amounts, or malformed JSON', async () => {
  const loggedMessages: string[] = [];
  const logger = {
    info: (...args: unknown[]) => loggedMessages.push(args.map(String).join(' ')),
    error: (...args: unknown[]) => loggedMessages.push(args.map(String).join(' ')),
  };

  const invalidPayloads: Array<{ label: string; body: string }> = [
    { label: 'malformed JSON', body: '{bad json' },
    {
      label: 'invalid contractAddress',
      body: JSON.stringify({
        contractAddress: '0x1234',
        userAddress: VALID_USER,
        amount: '100',
      }),
    },
    {
      label: 'invalid userAddress',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: 'not-an-address',
        amount: '100',
      }),
    },
    {
      label: 'negative amount',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
        amount: '-42',
      }),
    },
    {
      label: 'decimal amount',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
        amount: '12.34',
      }),
    },
    {
      label: 'non-numeric amount',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
        amount: 'abc987654',
      }),
    },
    {
      label: 'missing amount',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
      }),
    },
    {
      label: 'numeric JSON amount instead of string',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
        amount: 555666,
      }),
    },
    {
      label: 'invalid mixed-case checksum',
      body: JSON.stringify({
        contractAddress: '0xAbCdEf1234567890AbCdEf1234567890aBcDeF12',
        userAddress: VALID_USER,
        amount: '100',
      }),
    },
    {
      label: 'uint64 overflow',
      body: JSON.stringify({
        contractAddress: VALID_CONTRACT,
        userAddress: VALID_USER,
        amount: '18446744073709551616',
      }),
    },
  ];

  await withServer(
    createMockEncryptor(),
    async (baseUrl) => {
      for (const tc of invalidPayloads) {
        const res = await fetch(`${baseUrl}/encrypt`, {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: tc.body,
        });
        assert.equal(res.status, 400, `Expected 400 for ${tc.label}`);
        const data = (await res.json()) as { error?: string };
        assert.ok(typeof data.error === 'string' && data.error.length > 0);
      }
    },
    logger,
  );

  // Ensure plaintext amounts are never echoed in logs
  const joinedLogs = loggedMessages.join('\n');
  assert.equal(joinedLogs.includes('-42'), false);
  assert.equal(joinedLogs.includes('555666'), false);
  assert.equal(joinedLogs.includes('18446744073709551616'), false);
});

test('POST /encrypt returns 500 without logging plaintext when encryptor throws', async () => {
  const loggedMessages: string[] = [];
  const logger = {
    info: (...args: unknown[]) => loggedMessages.push(args.map(String).join(' ')),
    error: (...args: unknown[]) => loggedMessages.push(args.map(String).join(' ')),
  };

  const failingEncryptor = createMockEncryptor({
    error: new Error('relayer unavailable'),
  });

  await withServer(
    failingEncryptor,
    async (baseUrl) => {
      const res = await fetch(`${baseUrl}/encrypt`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({
          contractAddress: VALID_CONTRACT,
          userAddress: VALID_USER,
          amount: '9988776655',
        }),
      });
      assert.equal(res.status, 500);
      const data = (await res.json()) as { error?: string };
      assert.equal(data.error, 'Encryption failed');
    },
    logger,
  );

  assert.equal(loggedMessages.join('\n').includes('9988776655'), false);
});

test('encryptUint64 rejects if SDK returns no handles', async () => {
  const emptyHandlesMock: Encryptor = {
    createEncryptedInput() {
      return {
        add64() {
          return {
            async encrypt() {
              return { handles: [], inputProof: new Uint8Array([0x01]) };
            },
          };
        },
      };
    },
  };

  await assert.rejects(
    () => encryptUint64(emptyHandlesMock, VALID_CONTRACT, VALID_USER, 100n),
    /handle/i,
  );
});
