const ZERO_ADDRESS = '0x0000000000000000000000000000000000000000' as `0x${string}`;

function getEnvAddress(
  value: string | undefined,
  fallback: `0x${string}` = ZERO_ADDRESS,
): `0x${string}` {
  const trimmed = value?.trim();
  if (trimmed && /^0x[0-9a-fA-F]{40}$/.test(trimmed)) {
    return trimmed as `0x${string}`;
  }
  return fallback;
}

export const CONTRACT_ADDRESSES = {
  FACTORY: getEnvAddress(import.meta.env.VITE_FACTORY_ADDRESS),
  USDC_MOCK: getEnvAddress(import.meta.env.VITE_USDC_MOCK_ADDRESS),
  CUSDC_MOCK: getEnvAddress(import.meta.env.VITE_CUSDC_MOCK_ADDRESS),
  DEFAULT_POOL: getEnvAddress(import.meta.env.VITE_DEFAULT_POOL_ADDRESS),
  // Backwards-compatible aliases for legacy UI shell components
  USDC: getEnvAddress(import.meta.env.VITE_USDC_MOCK_ADDRESS),
  DEMO_POOL: getEnvAddress(import.meta.env.VITE_DEFAULT_POOL_ADDRESS),
} as const;

export const isConfiguredAddress = (addr?: `0x${string}`): boolean =>
  Boolean(addr && addr.toLowerCase() !== ZERO_ADDRESS);

export const USDCMockABI = [
  {
    type: 'function',
    name: 'name',
    inputs: [],
    outputs: [{ type: 'string' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'symbol',
    inputs: [],
    outputs: [{ type: 'string' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'decimals',
    inputs: [],
    outputs: [{ type: 'uint8' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'balanceOf',
    inputs: [{ name: 'account', type: 'address' }],
    outputs: [{ type: 'uint256' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'allowance',
    inputs: [
      { name: 'owner', type: 'address' },
      { name: 'spender', type: 'address' },
    ],
    outputs: [{ type: 'uint256' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'approve',
    inputs: [
      { name: 'spender', type: 'address' },
      { name: 'value', type: 'uint256' },
    ],
    outputs: [{ type: 'bool' }],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'mint',
    inputs: [
      { name: 'to', type: 'address' },
      { name: 'amount', type: 'uint256' },
    ],
    outputs: [],
    stateMutability: 'nonpayable',
  },
] as const;

export const cUSDCMockABI = [
  {
    type: 'function',
    name: 'name',
    inputs: [],
    outputs: [{ type: 'string' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'symbol',
    inputs: [],
    outputs: [{ type: 'string' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'decimals',
    inputs: [],
    outputs: [{ type: 'uint8' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'underlying',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'rate',
    inputs: [],
    outputs: [{ type: 'uint256' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'isOperator',
    inputs: [
      { name: 'holder', type: 'address' },
      { name: 'spender', type: 'address' },
    ],
    outputs: [{ type: 'bool' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'setOperator',
    inputs: [
      { name: 'operator', type: 'address' },
      { name: 'until', type: 'uint48' },
    ],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'confidentialBalanceOf',
    inputs: [{ name: 'account', type: 'address' }],
    outputs: [{ type: 'bytes32' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'confidentialTotalSupply',
    inputs: [],
    outputs: [{ type: 'bytes32' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'wrap',
    inputs: [
      { name: 'to', type: 'address' },
      { name: 'amount', type: 'uint256' },
    ],
    outputs: [{ type: 'bytes32' }],
    stateMutability: 'nonpayable',
  },
] as const;

export const ConfidentialRBFPoolABI = [
  {
    type: 'function',
    name: 'REPAYMENT_MULTIPLIER_BPS',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'BPS_DENOMINATOR',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'cUSDC',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'startup',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'oracle',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'owner',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'platformFeeRecipient',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'fundingGoal',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'revenueShareBps',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'platformOriginationFeeBps',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'platformServicingFeeBps',
    inputs: [],
    outputs: [{ type: 'uint64' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'state',
    inputs: [],
    outputs: [{ type: 'uint8' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'invest',
    inputs: [
      { name: 'encryptedAmount', type: 'bytes32' },
      { name: 'inputProof', type: 'bytes' },
    ],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'activatePool',
    inputs: [],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'depositRevenue',
    inputs: [
      { name: 'encryptedRevenue', type: 'bytes32' },
      { name: 'inputProof', type: 'bytes' },
    ],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'claimYield',
    inputs: [],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'completePool',
    inputs: [],
    outputs: [],
    stateMutability: 'nonpayable',
  },
  {
    type: 'function',
    name: 'getMyPosition',
    inputs: [{ name: 'investor', type: 'address' }],
    outputs: [
      { name: 'principal', type: 'bytes32' },
      { name: 'capAmount', type: 'bytes32' },
      { name: 'claimableYield', type: 'bytes32' },
      { name: 'claimedYield', type: 'bytes32' },
    ],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'getPoolTotals',
    inputs: [],
    outputs: [
      { name: 'totalPrincipal', type: 'bytes32' },
      { name: 'totalRepaid', type: 'bytes32' },
    ],
    stateMutability: 'view',
  },
  {
    type: 'event',
    name: 'Invested',
    inputs: [{ name: 'investor', type: 'address', indexed: true }],
  },
  {
    type: 'event',
    name: 'PoolActivated',
    inputs: [],
  },
  {
    type: 'event',
    name: 'RevenueDeposited',
    inputs: [{ name: 'depositor', type: 'address', indexed: true }],
  },
  {
    type: 'event',
    name: 'YieldClaimed',
    inputs: [{ name: 'investor', type: 'address', indexed: true }],
  },
  {
    type: 'event',
    name: 'PoolCompleted',
    inputs: [],
  },
] as const;

export const ConfidentialRBFPoolFactoryABI = [
  {
    type: 'function',
    name: 'cUSDC',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'platformFeeRecipient',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'owner',
    inputs: [],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'totalPools',
    inputs: [],
    outputs: [{ type: 'uint256' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'allPools',
    inputs: [{ name: '', type: 'uint256' }],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'startupPools',
    inputs: [
      { name: '', type: 'address' },
      { name: '', type: 'uint256' },
    ],
    outputs: [{ type: 'address' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'getStartupPools',
    inputs: [{ name: 'startup', type: 'address' }],
    outputs: [{ type: 'address[]' }],
    stateMutability: 'view',
  },
  {
    type: 'function',
    name: 'createPool',
    inputs: [
      { name: '_startup', type: 'address' },
      { name: '_oracle', type: 'address' },
      { name: '_fundingGoal', type: 'uint64' },
      { name: '_revenueShareBps', type: 'uint64' },
      { name: '_platformOriginationFeeBps', type: 'uint64' },
      { name: '_platformServicingFeeBps', type: 'uint64' },
    ],
    outputs: [{ name: 'poolAddress', type: 'address' }],
    stateMutability: 'nonpayable',
  },
  {
    type: 'event',
    name: 'PoolCreated',
    inputs: [
      { name: 'poolAddress', type: 'address', indexed: true },
      { name: 'startup', type: 'address', indexed: true },
      { name: 'fundingGoal', type: 'uint64', indexed: false },
      { name: 'revenueShareBps', type: 'uint64', indexed: false },
    ],
  },
] as const;

// Backwards-compatible aliases for unchanged shell components (Navbar, App, AdminView)
export const ERC20_ABI = USDCMockABI;
export const FACTORY_ABI = ConfidentialRBFPoolFactoryABI;
export const RBF_POOL_ABI = ConfidentialRBFPoolABI;

export const DEFAULT_POOL_ABI = [
  {
    type: 'function',
    name: 'totalReserve',
    inputs: [],
    outputs: [{ type: 'uint256' }],
    stateMutability: 'view',
  },
] as const;
