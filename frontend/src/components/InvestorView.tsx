import React, { useState } from 'react';
import {
  useAccount,
  usePublicClient,
  useReadContract,
  useWriteContract,
  useWaitForTransactionReceipt,
} from 'wagmi';
import { formatUnits, parseUnits } from 'viem';
import {
  TrendingUp,
  DollarSign,
  Award,
  RefreshCw,
  CheckCircle2,
  Clock,
  Layers,
  Shield,
  Lock,
  Unlock,
  KeyRound,
  AlertTriangle,
  ArrowRightLeft,
} from 'lucide-react';
import {
  CONTRACT_ADDRESSES,
  ConfidentialRBFPoolABI,
  USDCMockABI,
  cUSDCMockABI,
  isConfiguredAddress,
} from '../config/contracts';
import { useFhevm } from '../hooks/useFhevm';

const POOL_STATES = ['Funding', 'Active', 'Completed'] as const;
const UINT64_MAX = 0xffffffffffffffffn;
const ZERO_HANDLE =
  '0x0000000000000000000000000000000000000000000000000000000000000000' as `0x${string}`;

interface InvestorViewProps {
  selectedPool: `0x${string}`;
  onSelectPool: (pool: `0x${string}`) => void;
  availablePools: `0x${string}`[];
  onRefreshPools: () => void;
}

interface MaskedValueProps {
  handle?: `0x${string}`;
  decryptedMap: Record<string, bigint | boolean | `0x${string}`>;
  suffix?: string;
  className?: string;
}

const MaskedValue: React.FC<MaskedValueProps> = ({
  handle,
  decryptedMap,
  suffix = 'cUSDC',
  className = 'text-xl font-bold font-mono text-white mt-1 block',
}) => {
  const isZero = !handle || handle.toLowerCase() === ZERO_HANDLE;
  const rawValue = handle ? decryptedMap[handle] : undefined;
  const hasDecrypted = rawValue !== undefined;

  const tooltip = isZero
    ? 'Uninitialized handle (0x000...000)'
    : `Encrypted handle: ${handle}${hasDecrypted ? '' : ' — click Decrypt via EIP-712'}`;

  if (hasDecrypted && typeof rawValue === 'bigint') {
    const formatted = Number(formatUnits(rawValue, 6)).toLocaleString(undefined, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 6,
    });
    return (
      <span className={className} title={tooltip}>
        {formatted} {suffix}
      </span>
    );
  }

  return (
    <span
      className={`${className} cursor-help inline-flex items-center space-x-1.5`}
      title={tooltip}
    >
      <span>••••••</span>
      <Lock className="w-3.5 h-3.5 text-slate-500 shrink-0" />
    </span>
  );
};

export const InvestorView: React.FC<InvestorViewProps> = ({
  selectedPool,
  onSelectPool,
  availablePools,
  onRefreshPools,
}) => {
  const { address, isConnected } = useAccount();
  const publicClient = usePublicClient();
  const fhevm = useFhevm();

  const [investAmount, setInvestAmount] = useState('1000');
  const [wrapAmount, setWrapAmount] = useState('5000');
  const [wrapStatus, setWrapStatus] = useState<string | null>(null);
  const [isWrapping, setIsWrapping] = useState(false);
  const [isEncrypting, setIsEncrypting] = useState(false);
  const [isDecryptingPosition, setIsDecryptingPosition] = useState(false);
  const [isDecryptingBalance, setIsDecryptingBalance] = useState(false);
  const [decryptedValues, setDecryptedValues] = useState<
    Record<string, bigint | boolean | `0x${string}`>
  >({});
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  const poolConfigured = isConfiguredAddress(selectedPool);

  // Public pool parameters
  const { data: stateIndex, refetch: refetchState } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'state',
    query: { enabled: poolConfigured },
  });

  const { data: fundingGoal, refetch: refetchGoal } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'fundingGoal',
    query: { enabled: poolConfigured },
  });

  const { data: revenueShareBps } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'revenueShareBps',
    query: { enabled: poolConfigured },
  });

  const { data: repaymentMultiplierBps } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'REPAYMENT_MULTIPLIER_BPS',
    query: { enabled: poolConfigured },
  });

  const { data: servicingFeeBps } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'platformServicingFeeBps',
    query: { enabled: poolConfigured },
  });

  const { data: poolCusdcAddress } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'cUSDC',
    query: { enabled: poolConfigured },
  });

  const cUsdcAddress = (
    poolCusdcAddress && isConfiguredAddress(poolCusdcAddress)
      ? poolCusdcAddress
      : CONTRACT_ADDRESSES.CUSDC_MOCK
  ) as `0x${string}`;
  const usdcAddress = CONTRACT_ADDRESSES.USDC_MOCK;
  const cUsdcConfigured = isConfiguredAddress(cUsdcAddress);
  const usdcConfigured = isConfiguredAddress(usdcAddress);

  // Confidential investor position handles
  const { data: myPosition, refetch: refetchPosition } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'getMyPosition',
    args: address ? [address] : undefined,
    query: { enabled: poolConfigured && Boolean(address) },
  });

  // cUSDCMock operator authorization & confidential balance
  const { data: isOperator, refetch: refetchOperator } = useReadContract({
    address: cUsdcAddress,
    abi: cUSDCMockABI,
    functionName: 'isOperator',
    args: address && poolConfigured ? [address, selectedPool] : undefined,
    query: { enabled: cUsdcConfigured && poolConfigured && Boolean(address) },
  });

  const { data: cUsdcBalanceHandle, refetch: refetchCusdcBalance } =
    useReadContract({
      address: cUsdcAddress,
      abi: cUSDCMockABI,
      functionName: 'confidentialBalanceOf',
      args: address ? [address] : undefined,
      query: { enabled: cUsdcConfigured && Boolean(address) },
    });

  // Public USDCMock balance & allowance for 1-click mint/approve/wrap
  const { data: usdcBalance, refetch: refetchUsdcBalance } = useReadContract({
    address: usdcAddress,
    abi: USDCMockABI,
    functionName: 'balanceOf',
    args: address ? [address] : undefined,
    query: { enabled: usdcConfigured && Boolean(address) },
  });

  const { data: usdcAllowance, refetch: refetchUsdcAllowance } =
    useReadContract({
      address: usdcAddress,
      abi: USDCMockABI,
      functionName: 'allowance',
      args: address && cUsdcConfigured ? [address, cUsdcAddress] : undefined,
      query: { enabled: usdcConfigured && cUsdcConfigured && Boolean(address) },
    });

  const {
    writeContractAsync,
    data: txHash,
    isPending,
    error: writeError,
    reset: resetWrite,
  } = useWriteContract();
  const {
    isLoading: isConfirming,
    isSuccess: isConfirmed,
    error: receiptError,
  } = useWaitForTransactionReceipt({ hash: txHash });

  const refreshAll = () => {
    refetchState();
    refetchGoal();
    refetchPosition();
    refetchOperator();
    refetchCusdcBalance();
    refetchUsdcBalance();
    refetchUsdcAllowance();
  };

  React.useEffect(() => {
    setActionError(null);
    setActionSuccess(null);
  }, [selectedPool, address]);

  React.useEffect(() => {
    refreshAll();
  }, [selectedPool, isConfirmed, address]);

  const principalHandle = myPosition?.[0];
  const capHandle = myPosition?.[1];
  const claimableHandle = myPosition?.[2];
  const claimedHandle = myPosition?.[3];

  const stateStr =
    stateIndex !== undefined ? POOL_STATES[stateIndex] ?? 'Unknown' : 'Loading';
  const goalNum = fundingGoal ? Number(formatUnits(fundingGoal, 6)) : 0;
  const multiplierBpsNum = repaymentMultiplierBps
    ? Number(repaymentMultiplierBps)
    : 13000;
  const capMultiple = multiplierBpsNum / 10000;
  const netRoiPercent = (capMultiple - 1) * 100;
  const revenueSharePct = revenueShareBps
    ? Number(revenueShareBps) / 100
    : 0;
  const servicingFeePct = servicingFeeBps
    ? Number(servicingFeeBps) / 100
    : 0;

  const usdcBalanceNum = usdcBalance ? Number(formatUnits(usdcBalance, 6)) : 0;
  const investInputVal = Number(investAmount) || 0;
  const investTargetReturn = investInputVal * capMultiple;
  const investNetProfit = investTargetReturn - investInputVal;

  const getFriendlyErrorMessage = (err: unknown): string => {
    if (!err) return 'Transaction failed. Please try again.';
    const e = err as { shortMessage?: string; details?: string; message?: string };
    const rawMsg = e.shortMessage || e.details || e.message || '';
    if (
      rawMsg.includes('User rejected') ||
      rawMsg.includes('User denied') ||
      rawMsg.includes('rejected the request')
    ) {
      return 'Request was rejected in your wallet.';
    }
    if (rawMsg.includes('Pool not in funding')) {
      return 'This pool is no longer in the Funding state.';
    }
    if (rawMsg.includes('Max investors reached')) {
      return 'This pool has reached its maximum investor count (100).';
    }
    if (rawMsg.includes('No position')) {
      return 'You do not have an active position in this pool yet.';
    }
    if (rawMsg.includes('ERC20InsufficientBalance')) {
      return 'Insufficient USDCMock balance.';
    }
    if (e.shortMessage) {
      return e.shortMessage;
    }
    return rawMsg
      ? rawMsg.split('\n')[0].slice(0, 200)
      : 'Operation failed. Please check your wallet and network (BSC Testnet).';
  };

  const displayError =
    actionError ||
    (writeError ? getFriendlyErrorMessage(writeError) : null) ||
    (receiptError ? getFriendlyErrorMessage(receiptError) : null);

  const waitForReceipt = async (hash: `0x${string}`, step = 'Transaction') => {
    if (!publicClient) {
      throw new Error(
        `Public client unavailable while waiting for ${step} confirmation.`,
      );
    }
    const receipt = await publicClient.waitForTransactionReceipt({ hash });
    if (receipt.status !== 'success') {
      throw new Error(`${step} transaction reverted on-chain.`);
    }
  };

  // 1-click helper: mint (if needed) -> approve (if needed) -> wrap USDCMock -> cUSDCMock
  const handleOneClickWrap = async () => {
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected || !address) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }
    if (!usdcConfigured || !cUsdcConfigured) {
      setActionError(
        'Set VITE_USDC_MOCK_ADDRESS and VITE_CUSDC_MOCK_ADDRESS in your frontend .env first.',
      );
      return;
    }

    let units: bigint;
    try {
      units = parseUnits(wrapAmount || '0', 6);
    } catch {
      setActionError('Enter a valid USDC amount (up to 6 decimals).');
      return;
    }
    if (units <= 0n || units > UINT64_MAX) {
      setActionError('Wrap amount must be greater than 0 and fit within uint64.');
      return;
    }

    setIsWrapping(true);
    try {
      const currentBal = usdcBalance ?? 0n;
      if (currentBal < units) {
        const deficit = units - currentBal;
        setWrapStatus(`1/3 Minting ${formatUnits(deficit, 6)} USDCMock...`);
        const mintHash = await writeContractAsync({
          address: usdcAddress,
          abi: USDCMockABI,
          functionName: 'mint',
          args: [address, deficit],
        });
        await waitForReceipt(mintHash, 'USDCMock mint');
      }

      const currentAllowance = usdcAllowance ?? 0n;
      if (currentAllowance < units) {
        setWrapStatus(`2/3 Approving ${formatUnits(units, 6)} USDCMock...`);
        const approveHash = await writeContractAsync({
          address: usdcAddress,
          abi: USDCMockABI,
          functionName: 'approve',
          args: [cUsdcAddress, units],
        });
        await waitForReceipt(approveHash, 'USDCMock approve');
      }

      setWrapStatus(`3/3 Wrapping ${formatUnits(units, 6)} USDCMock into cUSDCMock...`);
      const wrapHash = await writeContractAsync({
        address: cUsdcAddress,
        abi: cUSDCMockABI,
        functionName: 'wrap',
        args: [address, units],
      });
      await waitForReceipt(wrapHash, 'cUSDCMock wrap');

      setWrapStatus(null);
      setActionSuccess(
        `Wrapped ${Number(formatUnits(units, 6)).toLocaleString()} USDCMock into confidential cUSDCMock!`,
      );
      refreshAll();
    } catch (err) {
      console.error('Wrap flow failed:', err);
      setWrapStatus(null);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsWrapping(false);
    }
  };

  const handleSetOperator = async () => {
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected || !address) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }
    if (!cUsdcConfigured || !poolConfigured) {
      setActionError('Pool or cUSDCMock address is not configured.');
      return;
    }

    try {
      const until = Math.floor(Date.now() / 1000) + 30 * 86400; // 30 days
      await writeContractAsync({
        address: cUsdcAddress,
        abi: cUSDCMockABI,
        functionName: 'setOperator',
        args: [selectedPool, until],
      });
      setActionSuccess('Authorized pool as ERC-7984 operator for 30 days.');
    } catch (err) {
      console.error('setOperator failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleInvest = async () => {
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected || !address) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }
    if (!poolConfigured) {
      setActionError('Set VITE_DEFAULT_POOL_ADDRESS or select a deployed pool.');
      return;
    }
    if (stateIndex !== 0) {
      setActionError(
        `This pool is currently in "${stateStr}" state and closed to new investments.`,
      );
      return;
    }
    if (!isOperator) {
      setActionError(
        'Authorize this pool as an ERC-7984 operator before investing cUSDC.',
      );
      return;
    }

    let amountUnits: bigint;
    try {
      amountUnits = parseUnits(investAmount || '0', 6);
    } catch {
      setActionError('Enter a valid cUSDC amount (up to 6 decimals).');
      return;
    }
    if (amountUnits <= 0n || amountUnits > UINT64_MAX) {
      setActionError('Investment amount must be greater than 0 and fit within uint64.');
      return;
    }

    setIsEncrypting(true);
    try {
      const { handle, inputProof } = await fhevm.encryptAmount(
        selectedPool,
        address,
        amountUnits,
      );
      setIsEncrypting(false);

      await writeContractAsync({
        address: selectedPool,
        abi: ConfidentialRBFPoolABI,
        functionName: 'invest',
        args: [handle, inputProof],
      });
      setActionSuccess('Encrypted investment submitted to BSC Testnet.');
    } catch (err) {
      console.error('Confidential invest failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsEncrypting(false);
    }
  };

  const handleClaimYield = async () => {
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }

    try {
      await writeContractAsync({
        address: selectedPool,
        abi: ConfidentialRBFPoolABI,
        functionName: 'claimYield',
      });
      setActionSuccess('Claim transaction submitted (branchless encrypted transfer).');
    } catch (err) {
      console.error('Claim yield failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleDecryptPosition = async () => {
    setActionError(null);
    if (!isConnected || !address) {
      setActionError('Connect your wallet to sign the EIP-712 decryption request.');
      return;
    }
    if (!myPosition) {
      setActionError('No encrypted position handles loaded yet.');
      return;
    }

    setIsDecryptingPosition(true);
    try {
      const decrypted = await fhevm.decryptUserHandles(selectedPool, [
        myPosition[0],
        myPosition[1],
        myPosition[2],
        myPosition[3],
      ]);
      setDecryptedValues((prev) => ({ ...prev, ...decrypted }));
    } catch (err) {
      console.error('Position decrypt failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsDecryptingPosition(false);
    }
  };

  const handleDecryptCusdcBalance = async () => {
    setActionError(null);
    if (!isConnected || !address) {
      setActionError('Connect your wallet to sign the EIP-712 decryption request.');
      return;
    }
    if (!cUsdcBalanceHandle) {
      setActionError('No encrypted cUSDC balance handle loaded yet.');
      return;
    }

    setIsDecryptingBalance(true);
    try {
      const decrypted = await fhevm.decryptUserHandles(cUsdcAddress, [
        cUsdcBalanceHandle,
      ]);
      setDecryptedValues((prev) => ({ ...prev, ...decrypted }));
    } catch (err) {
      console.error('Balance decrypt failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsDecryptingBalance(false);
    }
  };

  const isBusy = isPending || isConfirming || isEncrypting || isWrapping;

  return (
    <div className="space-y-8">
      {/* Pool Selector & FHE Status Bar */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-4 rounded-xl bg-navy-900 border border-slate-800">
        <div className="flex items-center space-x-3 flex-wrap gap-y-2">
          <Layers className="w-5 h-5 text-brand-400" />
          <span className="text-sm font-semibold text-white">Target Pool:</span>
          <select
            value={selectedPool}
            onChange={(e) => onSelectPool(e.target.value as `0x${string}`)}
            className="bg-slate-800 border border-slate-700 rounded-lg px-3 py-1.5 text-xs font-mono text-white focus:outline-none focus:border-brand-500"
          >
            {availablePools.map((addr, idx) => (
              <option key={addr} value={addr}>
                {addr === CONTRACT_ADDRESSES.DEFAULT_POOL
                  ? `[Default Pool] ${addr.slice(0, 6)}...${addr.slice(-4)}`
                  : `Pool #${idx + 1} (${addr.slice(0, 6)}...${addr.slice(-4)})`}
              </option>
            ))}
          </select>

          <span
            className={`inline-flex items-center space-x-1.5 px-2.5 py-1 rounded-full text-[11px] font-medium border ${
              fhevm.isReady
                ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                : fhevm.error
                ? 'bg-red-500/10 text-red-400 border-red-500/30'
                : 'bg-amber-500/10 text-amber-300 border-amber-500/30'
            }`}
            title={fhevm.error || 'Zama Relayer SDK status for BSC Testnet (97)'}
          >
            <Shield className="w-3 h-3" />
            <span>
              {fhevm.isReady
                ? 'FHE Ready (BSC 97)'
                : fhevm.isInitializing
                ? 'Initializing FHE...'
                : 'FHE Offline'}
            </span>
          </span>
        </div>

        <button
          onClick={() => {
            onRefreshPools();
            refreshAll();
          }}
          className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-750 text-slate-300 text-xs font-medium border border-slate-700 transition"
        >
          <RefreshCw className="w-3.5 h-3.5 text-brand-400" />
          <span>Sync Pool</span>
        </button>
      </div>

      {!poolConfigured && (
        <div className="p-4 rounded-xl bg-amber-950/30 border border-amber-500/30 text-xs text-amber-200 flex items-start space-x-2.5">
          <AlertTriangle className="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
          <span>
            No pool address configured. Set <code>VITE_DEFAULT_POOL_ADDRESS</code>,{' '}
            <code>VITE_FACTORY_ADDRESS</code>, <code>VITE_USDC_MOCK_ADDRESS</code>, and{' '}
            <code>VITE_CUSDC_MOCK_ADDRESS</code> in <code>frontend/.env</code> for BSC
            Testnet (Chain ID 97).
          </span>
        </div>
      )}

      {/* Pool Header Overview */}
      <div className="relative overflow-hidden rounded-2xl bg-gradient-to-b from-slate-900 via-navy-900 to-navy-950 border border-slate-800 p-6 md:p-8">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center space-x-3 flex-wrap gap-y-2">
              <h1 className="text-2xl md:text-3xl font-bold text-white tracking-tight">
                Confidential RBF Pool
              </h1>
              <span className="px-2.5 py-1 text-xs font-bold rounded-full bg-slate-800 border border-slate-700 text-slate-300">
                ERC-7984 cUSDC
              </span>
              <span
                className={`px-3 py-1 text-xs font-semibold rounded-full border ${
                  stateIndex === 1
                    ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/30'
                    : stateIndex === 2
                    ? 'bg-blue-500/10 text-blue-400 border-blue-500/30'
                    : 'bg-amber-500/10 text-amber-400 border-amber-500/30'
                }`}
              >
                {stateStr}
              </span>
            </div>
            <p className="mt-2 text-sm text-slate-400 max-w-2xl">
              End-to-end confidential revenue-based financing on BNB Smart Chain Testnet
              (97). Principals, repayment caps, yields, and pool totals stay encrypted as{' '}
              <code>euint64</code> handles.
            </p>
          </div>

          <div className="text-xs font-mono text-slate-400 space-y-1">
            <div>
              Pool: <span className="text-slate-300">{selectedPool}</span>
            </div>
            <div>
              cUSDCMock: <span className="text-slate-300">{cUsdcAddress}</span>
            </div>
          </div>
        </div>

        {/* Public Pool Parameters */}
        <div className="mt-8 grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="p-4 rounded-xl bg-slate-800/40 border border-slate-700/50">
            <span className="text-xs text-slate-400 block">Public Funding Goal</span>
            <span className="text-xl font-bold font-mono text-white mt-1 block">
              ${goalNum.toLocaleString(undefined, { maximumFractionDigits: 2 })} cUSDC
            </span>
          </div>
          <div className="p-4 rounded-xl bg-slate-800/40 border border-slate-700/50">
            <span className="text-xs text-slate-400 block">Repayment Cap Multiple</span>
            <span className="text-xl font-bold font-mono text-brand-400 mt-1 block">
              {capMultiple.toFixed(2)}x (+{netRoiPercent.toFixed(0)}% ROI)
            </span>
          </div>
          <div className="p-4 rounded-xl bg-slate-800/40 border border-slate-700/50">
            <span className="text-xs text-slate-400 block">Revenue Share / Servicing Fee</span>
            <span className="text-xl font-bold font-mono text-indigo-300 mt-1 block">
              {revenueSharePct.toFixed(2)}% / {servicingFeePct.toFixed(2)}%
            </span>
          </div>
        </div>
      </div>

      {/* Main Content Grid */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Left: Encrypted Position & 1-Click Wrapper */}
        <div className="lg:col-span-2 space-y-6">
          {/* Investor Encrypted Position Card */}
          <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <h2 className="text-lg font-bold text-white flex items-center space-x-2">
                <Award className="w-5 h-5 text-brand-400" />
                <span>Your Encrypted Position</span>
              </h2>

              <button
                type="button"
                onClick={handleDecryptPosition}
                disabled={
                  !isConnected ||
                  !poolConfigured ||
                  !myPosition ||
                  isDecryptingPosition
                }
                className="inline-flex items-center justify-center space-x-2 px-4 py-2 rounded-lg bg-indigo-500 hover:bg-indigo-600 disabled:bg-slate-800 disabled:text-slate-500 text-white font-semibold text-xs transition"
              >
                {isDecryptingPosition ? (
                  <Clock className="w-3.5 h-3.5 animate-spin" />
                ) : (
                  <Unlock className="w-3.5 h-3.5" />
                )}
                <span>
                  {isDecryptingPosition
                    ? 'Decrypting via EIP-712...'
                    : 'Decrypt Position (EIP-712)'}
                </span>
              </button>
            </div>

            <div className="mt-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Principal</span>
                <MaskedValue
                  handle={principalHandle}
                  decryptedMap={decryptedValues}
                  className="text-lg font-bold font-mono text-white mt-1"
                />
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">
                  Repayment Cap ({capMultiple.toFixed(2)}x)
                </span>
                <MaskedValue
                  handle={capHandle}
                  decryptedMap={decryptedValues}
                  className="text-lg font-bold font-mono text-indigo-300 mt-1"
                />
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Claimable Yield</span>
                <MaskedValue
                  handle={claimableHandle}
                  decryptedMap={decryptedValues}
                  className="text-lg font-bold font-mono text-emerald-400 mt-1"
                />
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Claimed Yield</span>
                <MaskedValue
                  handle={claimedHandle}
                  decryptedMap={decryptedValues}
                  className="text-lg font-bold font-mono text-brand-400 mt-1"
                />
              </div>
            </div>

            <p className="mt-4 text-[11px] text-slate-500">
              Hover over any <code>••••••</code> value to inspect its on-chain{' '}
              <code>euint64</code> handle. Only your connected wallet holds ACL
              decryption rights.
            </p>

            <div className="mt-6 flex flex-wrap gap-4">
              <button
                onClick={handleClaimYield}
                disabled={!isConnected || !poolConfigured || isBusy}
                className="flex-1 min-w-[200px] inline-flex justify-center items-center space-x-2 px-5 py-3 rounded-lg bg-emerald-500 hover:bg-emerald-600 disabled:bg-slate-800 disabled:text-slate-600 text-navy-950 font-bold text-sm transition shadow-lg shadow-emerald-500/10 active:scale-95"
              >
                <DollarSign className="w-4 h-4" />
                <span>Claim Encrypted Yield</span>
              </button>
            </div>
          </div>

          {/* 1-Click USDCMock -> cUSDCMock Wrapper Helper */}
          <div className="rounded-xl bg-gradient-to-r from-slate-900 via-navy-900 to-indigo-950/30 border border-indigo-500/30 p-6 shadow-xl space-y-4">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
              <div className="flex items-center space-x-2">
                <ArrowRightLeft className="w-5 h-5 text-indigo-400" />
                <h2 className="text-lg font-bold text-white">
                  1-Click USDCMock → cUSDCMock Wrapper
                </h2>
              </div>
              <button
                type="button"
                onClick={handleDecryptCusdcBalance}
                disabled={!isConnected || !cUsdcConfigured || isDecryptingBalance}
                className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 disabled:opacity-50 text-xs text-slate-200 border border-slate-700 transition"
              >
                <Unlock className="w-3.5 h-3.5 text-brand-400" />
                <span>
                  {isDecryptingBalance ? 'Decrypting...' : 'Decrypt cUSDC Balance'}
                </span>
              </button>
            </div>

            <p className="text-xs text-slate-400">
              Automatically mints any missing testnet <code>USDCMock</code>, approves{' '}
              <code>cUSDCMock</code>, and calls <code>wrap(to, amount)</code> to receive
              confidential ERC-7984 tokens.
            </p>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div className="p-3.5 rounded-lg bg-slate-800/50 border border-slate-700/60">
                <span className="text-[11px] text-slate-400 block">
                  Public USDCMock Balance
                </span>
                <span className="text-base font-bold font-mono text-white mt-0.5 block">
                  {usdcBalanceNum.toLocaleString(undefined, {
                    minimumFractionDigits: 2,
                    maximumFractionDigits: 6,
                  })}{' '}
                  USDC
                </span>
              </div>
              <div className="p-3.5 rounded-lg bg-slate-800/50 border border-slate-700/60">
                <span className="text-[11px] text-slate-400 block">
                  Confidential cUSDCMock Balance
                </span>
                <MaskedValue
                  handle={cUsdcBalanceHandle}
                  decryptedMap={decryptedValues}
                  className="text-base font-bold font-mono text-emerald-400 mt-0.5"
                />
              </div>
            </div>

            <div className="flex flex-col sm:flex-row gap-3 items-stretch sm:items-end">
              <div className="flex-1">
                <label className="text-[11px] text-slate-400 block mb-1">
                  Amount to Wrap (USDCMock → cUSDCMock)
                </label>
                <input
                  type="number"
                  min="0"
                  step="any"
                  value={wrapAmount}
                  onChange={(e) => setWrapAmount(e.target.value)}
                  className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm focus:outline-none focus:border-indigo-500"
                  placeholder="5000"
                />
              </div>
              <button
                type="button"
                onClick={handleOneClickWrap}
                disabled={
                  !isConnected || !usdcConfigured || !cUsdcConfigured || isBusy
                }
                className="px-5 py-2.5 rounded-lg bg-indigo-500 hover:bg-indigo-600 disabled:bg-slate-800 disabled:text-slate-500 text-white font-bold text-sm transition active:scale-95"
              >
                {isWrapping ? 'Processing...' : 'Mint, Approve & Wrap'}
              </button>
            </div>

            {wrapStatus && (
              <div className="p-3 rounded-lg bg-slate-800/80 border border-slate-700 text-xs font-mono text-indigo-300 flex items-center space-x-2">
                <Clock className="w-3.5 h-3.5 animate-spin shrink-0" />
                <span>{wrapStatus}</span>
              </div>
            )}
          </div>
        </div>

        {/* Right: Operator Authorization & Encrypted Invest Form */}
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl h-fit space-y-5">
          <div>
            <h2 className="text-lg font-bold text-white flex items-center space-x-2">
              <TrendingUp className="w-5 h-5 text-brand-400" />
              <span>Fund This Pool (Confidential)</span>
            </h2>
            <p className="text-xs text-slate-400 mt-1">
              Your contribution is encrypted client-side in your browser using Zama fhEVM
              before reaching BSC Testnet.
            </p>
          </div>

          {/* ERC-7984 Operator Status */}
          <div
            className={`p-3 rounded-lg border text-xs flex items-center justify-between gap-2 ${
              isOperator
                ? 'bg-emerald-950/30 border-emerald-500/30 text-emerald-300'
                : 'bg-amber-950/30 border-amber-500/30 text-amber-300'
            }`}
          >
            <div className="flex items-center space-x-2">
              <KeyRound className="w-4 h-4 shrink-0" />
              <span>
                {isOperator
                  ? 'Pool authorized as ERC-7984 operator'
                  : 'Pool needs ERC-7984 operator approval'}
              </span>
            </div>
            {!isOperator && (
              <button
                type="button"
                onClick={handleSetOperator}
                disabled={
                  !isConnected || !cUsdcConfigured || !poolConfigured || isBusy
                }
                className="px-2.5 py-1 rounded bg-amber-500 hover:bg-amber-400 disabled:opacity-50 text-navy-950 font-bold text-[11px] shrink-0"
              >
                Authorize
              </button>
            )}
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Contribution Amount (cUSDC)
            </label>
            <div className="relative">
              <input
                type="number"
                min="0"
                step="any"
                value={investAmount}
                onChange={(e) => {
                  setInvestAmount(e.target.value);
                  if (actionError) setActionError(null);
                }}
                disabled={stateIndex !== 0}
                className="w-full bg-slate-800/90 border border-slate-700 rounded-lg px-4 py-2.5 text-white font-mono text-sm focus:outline-none focus:border-brand-500 transition disabled:opacity-50"
                placeholder="1000"
              />
              <span className="absolute right-3 top-2.5 text-xs font-semibold text-slate-400">
                cUSDC
              </span>
            </div>
          </div>

          {investInputVal > 0 && (
            <div className="p-3.5 rounded-lg bg-slate-800/60 border border-slate-700/60 space-y-2 text-xs">
              <div className="flex items-center justify-between text-slate-400">
                <span>Contract Cap Multiple:</span>
                <span className="font-mono text-white font-semibold">
                  {capMultiple.toFixed(2)}x
                </span>
              </div>
              <div className="flex items-center justify-between text-slate-400">
                <span>Target Return Payout:</span>
                <span className="font-mono text-emerald-400 font-bold">
                  $
                  {investTargetReturn.toLocaleString(undefined, {
                    minimumFractionDigits: 2,
                    maximumFractionDigits: 2,
                  })}{' '}
                  cUSDC
                </span>
              </div>
              <div className="flex items-center justify-between text-slate-400">
                <span>Projected Net Profit:</span>
                <span className="font-mono text-emerald-400 font-semibold">
                  +$
                  {investNetProfit.toLocaleString(undefined, {
                    minimumFractionDigits: 2,
                    maximumFractionDigits: 2,
                  })}{' '}
                  cUSDC (+{netRoiPercent.toFixed(0)}% ROI)
                </span>
              </div>
            </div>
          )}

          {displayError && (
            <div className="p-3.5 rounded-lg bg-red-950/60 border border-red-500/50 text-xs text-red-200 flex items-start space-x-2.5">
              <AlertTriangle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
              <div className="flex-1">
                <div className="flex items-center justify-between">
                  <strong className="block text-red-300 font-bold mb-0.5">
                    Error
                  </strong>
                  <button
                    type="button"
                    onClick={() => {
                      setActionError(null);
                      resetWrite();
                    }}
                    className="text-slate-400 hover:text-white text-xs font-mono px-1"
                  >
                    ✕
                  </button>
                </div>
                <p className="text-red-200/90 leading-relaxed mt-0.5">
                  {displayError}
                </p>
              </div>
            </div>
          )}

          {actionSuccess && !displayError && (
            <div className="p-3 rounded-lg bg-emerald-950/40 border border-emerald-500/30 text-xs text-emerald-300 flex items-center space-x-2">
              <CheckCircle2 className="w-4 h-4 shrink-0" />
              <span>{actionSuccess}</span>
            </div>
          )}

          {stateIndex === 0 ? (
            <div className="space-y-2 pt-1">
              {!isOperator ? (
                <button
                  onClick={handleSetOperator}
                  disabled={
                    !isConnected || !cUsdcConfigured || !poolConfigured || isBusy
                  }
                  className="w-full py-3 rounded-lg bg-blue-500 hover:bg-blue-600 disabled:bg-slate-800 disabled:text-slate-500 text-white font-bold text-sm transition shadow-lg shadow-blue-500/20 active:scale-95"
                >
                  {isConfirming
                    ? 'Confirming Authorization...'
                    : 'Set Pool as ERC-7984 Operator'}
                </button>
              ) : (
                <button
                  onClick={handleInvest}
                  disabled={
                    !isConnected ||
                    !poolConfigured ||
                    isBusy ||
                    !investAmount
                  }
                  className="w-full py-3 rounded-lg bg-brand-500 hover:bg-brand-600 disabled:bg-slate-800 disabled:text-slate-500 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/20 active:scale-95"
                >
                  {isEncrypting
                    ? 'Encrypting Amount (Zama fhEVM)...'
                    : isConfirming
                    ? 'Confirming on BSC Testnet...'
                    : 'Encrypt & Invest cUSDC'}
                </button>
              )}
            </div>
          ) : (
            <div className="p-3 rounded-lg bg-slate-800/60 border border-slate-700/60 text-xs text-slate-400 text-center">
              This pool is currently in{' '}
              <strong className="text-brand-400">{stateStr}</strong> state.
              Crowdfunding is closed.
            </div>
          )}

          {(isEncrypting || isConfirming) && (
            <div className="flex items-center space-x-2 text-xs text-brand-400 justify-center">
              <Clock className="w-3.5 h-3.5 animate-spin" />
              <span>
                {isEncrypting
                  ? 'Generating ZK input proof via @zama-fhe/relayer-sdk...'
                  : 'Transaction confirming on BSC Testnet...'}
              </span>
            </div>
          )}
          {isConfirmed && !isEncrypting && (
            <div className="flex items-center space-x-2 text-xs text-emerald-400 justify-center">
              <CheckCircle2 className="w-3.5 h-3.5" />
              <span>Confirmed on BSC Testnet!</span>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
