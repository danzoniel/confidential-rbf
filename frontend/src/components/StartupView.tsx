import React, { useState } from 'react';
import {
  useAccount,
  useReadContract,
  useWriteContract,
  useWaitForTransactionReceipt,
} from 'wagmi';
import { formatUnits, isAddress, parseUnits } from 'viem';
import {
  Building2,
  Calculator,
  CheckCircle,
  XCircle,
  PlusCircle,
  Lock,
  Unlock,
  Upload,
  Clock,
  KeyRound,
  AlertTriangle,
  CheckCircle2,
  Shield,
} from 'lucide-react';
import {
  CONTRACT_ADDRESSES,
  ConfidentialRBFPoolABI,
  ConfidentialRBFPoolFactoryABI,
  cUSDCMockABI,
  isConfiguredAddress,
} from '../config/contracts';
import { useFhevm } from '../hooks/useFhevm';

const POOL_STATES = ['Funding', 'Active', 'Completed'] as const;
const UINT64_MAX = 0xffffffffffffffffn;
const ZERO_HANDLE =
  '0x0000000000000000000000000000000000000000000000000000000000000000' as `0x${string}`;

interface StartupViewProps {
  onPoolCreated: () => void;
  selectedPool: `0x${string}`;
}

interface MaskedTotalProps {
  handle?: `0x${string}`;
  decryptedMap: Record<string, bigint | boolean | `0x${string}`>;
  className?: string;
}

const MaskedTotal: React.FC<MaskedTotalProps> = ({
  handle,
  decryptedMap,
  className = 'text-white font-mono font-bold',
}) => {
  const isZero = !handle || handle.toLowerCase() === ZERO_HANDLE;
  const rawValue = handle ? decryptedMap[handle] : undefined;
  const tooltip = isZero
    ? 'Uninitialized handle (0x000...000)'
    : `Encrypted handle: ${handle}${rawValue !== undefined ? '' : ' — sign EIP-712 to decrypt'}`;

  if (rawValue !== undefined && typeof rawValue === 'bigint') {
    const formatted = Number(formatUnits(rawValue, 6)).toLocaleString(undefined, {
      minimumFractionDigits: 2,
      maximumFractionDigits: 6,
    });
    return (
      <span className={className} title={tooltip}>
        ${formatted} cUSDC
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

export const StartupView: React.FC<StartupViewProps> = ({
  onPoolCreated,
  selectedPool,
}) => {
  const { address, isConnected } = useAccount();
  const fhevm = useFhevm();

  // Underwriting calculator state
  const [mrr, setMrr] = useState('25000');
  const [churnRate, setChurnRate] = useState('3.5');

  // Encrypted revenue deposit state
  const [grossRevenue, setGrossRevenue] = useState('20000');
  const [isEncrypting, setIsEncrypting] = useState(false);
  const [isDecrypting, setIsDecrypting] = useState(false);
  const [decryptedTotals, setDecryptedTotals] = useState<
    Record<string, bigint | boolean | `0x${string}`>
  >({});
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  // Pool creation wizard state (matches ConfidentialRBFPoolFactory.createPool)
  const [oracleAddress, setOracleAddress] = useState('');
  const [fundingGoal, setFundingGoal] = useState('75000');
  const [revenueSharePct, setRevenueSharePct] = useState('5');
  const [originationFeePct, setOriginationFeePct] = useState('4');
  const [servicingFeePct, setServicingFeePct] = useState('1');

  const poolConfigured = isConfiguredAddress(selectedPool);
  const factoryConfigured = isConfiguredAddress(CONTRACT_ADDRESSES.FACTORY);

  const { data: poolState, refetch: refetchState } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'state',
    query: { enabled: poolConfigured },
  });

  const { data: startupAddress } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'startup',
    query: { enabled: poolConfigured },
  });

  const { data: poolOracleAddress } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'oracle',
    query: { enabled: poolConfigured },
  });

  const { data: poolFundingGoal } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'fundingGoal',
    query: { enabled: poolConfigured },
  });

  const { data: poolRevenueShareBps } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'revenueShareBps',
    query: { enabled: poolConfigured },
  });

  const { data: poolServicingFeeBps } = useReadContract({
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

  const { data: poolTotals, refetch: refetchTotals } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'getPoolTotals',
    query: { enabled: poolConfigured },
  });

  const cUsdcAddress = (
    poolCusdcAddress && isConfiguredAddress(poolCusdcAddress)
      ? poolCusdcAddress
      : CONTRACT_ADDRESSES.CUSDC_MOCK
  ) as `0x${string}`;
  const cUsdcConfigured = isConfiguredAddress(cUsdcAddress);

  const { data: isOperator, refetch: refetchOperator } = useReadContract({
    address: cUsdcAddress,
    abi: cUSDCMockABI,
    functionName: 'isOperator',
    args: address && poolConfigured ? [address, selectedPool] : undefined,
    query: { enabled: cUsdcConfigured && poolConfigured && Boolean(address) },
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

  React.useEffect(() => {
    if (isConfirmed) {
      refetchState();
      refetchTotals();
      refetchOperator();
      onPoolCreated();
    }
  }, [isConfirmed]);

  // Algorithmic Underwriting Rules (matching engine/internal/stripe/analytics.go)
  const mrrVal = Number(mrr) || 0;
  const churnVal = Number(churnRate) || 0;
  const isEligible = mrrVal >= 5000 && churnVal <= 8.0;
  const maxOffer = Math.min(250000, mrrVal * 3);

  const stateStr =
    poolState !== undefined ? POOL_STATES[poolState] ?? 'Unknown' : 'Loading';
  const totalPrincipalHandle = poolTotals?.[0];
  const totalRepaidHandle = poolTotals?.[1];

  const shareBps = poolRevenueShareBps ? Number(poolRevenueShareBps) : 0;
  const servicingBps = poolServicingFeeBps ? Number(poolServicingFeeBps) : 0;
  const grossRevNum = Number(grossRevenue) || 0;
  const estimatedShare = (grossRevNum * shareBps) / 10000;
  const estimatedFee = (estimatedShare * servicingBps) / 10000;
  const estimatedNetRoyalty = Math.max(0, estimatedShare - estimatedFee);

  const getFriendlyErrorMessage = (err: unknown): string => {
    if (!err) return 'Operation failed. Please try again.';
    const e = err as { shortMessage?: string; details?: string; message?: string };
    const rawMsg = e.shortMessage || e.details || e.message || '';
    if (
      rawMsg.includes('User rejected') ||
      rawMsg.includes('User denied') ||
      rawMsg.includes('rejected the request')
    ) {
      return 'Request was rejected in your wallet.';
    }
    if (rawMsg.includes('Unauthorized depositor')) {
      return 'Only the startup or oracle address can call depositRevenue().';
    }
    if (rawMsg.includes('Pool not active')) {
      return 'Revenue can only be deposited when the pool is in Active state.';
    }
    if (e.shortMessage) {
      return e.shortMessage;
    }
    return rawMsg
      ? rawMsg.split('\n')[0].slice(0, 200)
      : 'Transaction failed. Check wallet connection and BSC Testnet network.';
  };

  const displayError =
    actionError ||
    (writeError ? getFriendlyErrorMessage(writeError) : null) ||
    (receiptError ? getFriendlyErrorMessage(receiptError) : null);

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
      const until = Math.floor(Date.now() / 1000) + 30 * 86400;
      await writeContractAsync({
        address: cUsdcAddress,
        abi: cUSDCMockABI,
        functionName: 'setOperator',
        args: [selectedPool, until],
      });
      setActionSuccess('Authorized pool as ERC-7984 operator for revenue pulls.');
    } catch (err) {
      console.error('setOperator failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleDepositRevenue = async () => {
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected || !address) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }
    if (!poolConfigured) {
      setActionError('No pool address configured.');
      return;
    }
    if (poolState !== 1) {
      setActionError(
        `Pool is in "${stateStr}" state. Revenue deposits require an Active pool.`,
      );
      return;
    }
    if (!isOperator) {
      setActionError(
        'Authorize this pool as an ERC-7984 operator before depositing revenue.',
      );
      return;
    }

    let amountUnits: bigint;
    try {
      amountUnits = parseUnits(grossRevenue || '0', 6);
    } catch {
      setActionError('Enter a valid revenue amount (up to 6 decimals).');
      return;
    }
    if (amountUnits <= 0n || amountUnits > UINT64_MAX) {
      setActionError('Gross revenue must be greater than 0 and fit within uint64.');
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
        functionName: 'depositRevenue',
        args: [handle, inputProof],
      });
      setActionSuccess('Encrypted revenue deposit submitted to BSC Testnet.');
    } catch (err) {
      console.error('Encrypted depositRevenue failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsEncrypting(false);
    }
  };

  const handleDecryptPoolTotals = async () => {
    setActionError(null);
    if (!isConnected || !address) {
      setActionError('Connect your startup/owner wallet to decrypt pool totals.');
      return;
    }
    if (!poolTotals) {
      setActionError('Pool total handles are not loaded yet.');
      return;
    }

    setIsDecrypting(true);
    try {
      const decrypted = await fhevm.decryptUserHandles(selectedPool, [
        poolTotals[0],
        poolTotals[1],
      ]);
      setDecryptedTotals((prev) => ({ ...prev, ...decrypted }));
    } catch (err) {
      console.error('Pool totals decrypt failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    } finally {
      setIsDecrypting(false);
    }
  };

  const handleCreatePool = async (e: React.FormEvent) => {
    e.preventDefault();
    setActionError(null);
    setActionSuccess(null);
    resetWrite();

    if (!isConnected || !address) {
      setActionError('Connect your wallet on BSC Testnet first.');
      return;
    }
    if (!factoryConfigured) {
      setActionError('Set VITE_FACTORY_ADDRESS in frontend/.env first.');
      return;
    }

    const oracle = (oracleAddress.trim() || address) as `0x${string}`;
    if (!isAddress(oracle)) {
      setActionError('Enter a valid Oracle EVM address.');
      return;
    }

    let goalUnits: bigint;
    try {
      goalUnits = parseUnits(fundingGoal || '0', 6);
    } catch {
      setActionError('Enter a valid funding goal (up to 6 decimals).');
      return;
    }
    if (goalUnits <= 0n || goalUnits > UINT64_MAX) {
      setActionError('Funding goal must be > 0 and fit within uint64.');
      return;
    }

    let shareBpsVal: bigint;
    let origBpsVal: bigint;
    let servBpsVal: bigint;
    try {
      const sharePctNum = Number(revenueSharePct);
      const origPctNum = Number(originationFeePct);
      const servPctNum = Number(servicingFeePct);

      if (
        !Number.isFinite(sharePctNum) ||
        !Number.isFinite(origPctNum) ||
        !Number.isFinite(servPctNum)
      ) {
        setActionError('Revenue share and fee percentages must be valid finite numbers.');
        return;
      }

      const shareBpsInt = Math.round(sharePctNum * 100);
      const origBpsInt = Math.round(origPctNum * 100);
      const servBpsInt = Math.round(servPctNum * 100);

      if (shareBpsInt <= 0 || shareBpsInt > 10000) {
        setActionError('Revenue share must be greater than 0% and at most 100% (1–10000 bps).');
        return;
      }
      if (origBpsInt < 0 || origBpsInt >= 10000) {
        setActionError('Origination fee must be between 0% and less than 100% (0–9999 bps).');
        return;
      }
      if (servBpsInt < 0 || servBpsInt >= 10000) {
        setActionError('Servicing fee must be between 0% and less than 100% (0–9999 bps).');
        return;
      }

      shareBpsVal = BigInt(shareBpsInt);
      origBpsVal = BigInt(origBpsInt);
      servBpsVal = BigInt(servBpsInt);
    } catch {
      setActionError('Invalid percentage value entered for BPS conversion.');
      return;
    }

    try {
      await writeContractAsync({
        address: CONTRACT_ADDRESSES.FACTORY,
        abi: ConfidentialRBFPoolFactoryABI,
        functionName: 'createPool',
        args: [
          address,
          oracle,
          goalUnits,
          shareBpsVal,
          origBpsVal,
          servBpsVal,
        ],
      });
      setActionSuccess('Confidential RBF pool deployment submitted.');
    } catch (err) {
      console.error('createPool failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const isBusy = isPending || isConfirming || isEncrypting;

  return (
    <div className="space-y-8">
      {/* Header */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight flex items-center space-x-2">
            <Building2 className="w-6 h-6 text-brand-400" />
            <span>Startup Founder Portal</span>
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Monitor encrypted pool totals, deposit confidential revenue on BSC Testnet,
            and launch new pools via <code>ConfidentialRBFPoolFactory</code>.
          </p>
        </div>

        <span
          className={`inline-flex items-center space-x-1.5 px-2.5 py-1 rounded-full text-[11px] font-medium border w-fit ${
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

      {displayError && (
        <div className="p-3.5 rounded-lg bg-red-950/60 border border-red-500/50 text-xs text-red-200 flex items-start space-x-2.5">
          <AlertTriangle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
          <div className="flex-1">
            <p className="leading-relaxed">{displayError}</p>
          </div>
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
      )}

      {actionSuccess && !displayError && (
        <div className="p-3 rounded-lg bg-emerald-950/40 border border-emerald-500/30 text-xs text-emerald-300 flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 shrink-0" />
          <span>{actionSuccess}</span>
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
        {/* Encrypted Pool Totals Card */}
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl space-y-5">
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2">
            <div className="flex items-center space-x-2">
              <Lock className="w-5 h-5 text-brand-400" />
              <h2 className="text-lg font-bold text-white">Confidential Pool Totals</h2>
            </div>

            <button
              type="button"
              onClick={handleDecryptPoolTotals}
              disabled={!isConnected || !poolConfigured || !poolTotals || isDecrypting}
              className="inline-flex items-center justify-center space-x-1.5 px-3.5 py-2 rounded-lg bg-indigo-500 hover:bg-indigo-600 disabled:bg-slate-800 disabled:text-slate-500 text-white font-semibold text-xs transition"
            >
              {isDecrypting ? (
                <Clock className="w-3.5 h-3.5 animate-spin" />
              ) : (
                <Unlock className="w-3.5 h-3.5" />
              )}
              <span>
                {isDecrypting ? 'Decrypting...' : 'Decrypt Totals (EIP-712)'}
              </span>
            </button>
          </div>

          <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-700/60 space-y-3 text-sm">
            <div className="flex justify-between items-center">
              <span className="text-slate-400">Pool State</span>
              <span className="text-brand-400 font-semibold">{stateStr}</span>
            </div>
            <div className="flex justify-between items-center">
              <span className="text-slate-400">Public Funding Goal</span>
              <span className="text-white font-mono">
                $
                {poolFundingGoal
                  ? Number(formatUnits(poolFundingGoal, 6)).toLocaleString()
                  : '0'}{' '}
                cUSDC
              </span>
            </div>
            <div className="border-t border-slate-700/60 pt-3 flex justify-between items-center">
              <span className="text-slate-300">Total Encrypted Principal</span>
              <MaskedTotal
                handle={totalPrincipalHandle}
                decryptedMap={decryptedTotals}
                className="text-white font-mono font-bold text-base"
              />
            </div>
            <div className="flex justify-between items-center">
              <span className="text-slate-300">Total Encrypted Repaid</span>
              <MaskedTotal
                handle={totalRepaidHandle}
                decryptedMap={decryptedTotals}
                className="text-emerald-400 font-mono font-bold text-base"
              />
            </div>
          </div>

          <div className="text-xs text-slate-400 space-y-1 font-mono">
            <div>
              Startup: <span className="text-slate-300">{startupAddress || '—'}</span>
            </div>
            <div>
              Oracle: <span className="text-slate-300">{poolOracleAddress || '—'}</span>
            </div>
          </div>
          <p className="text-[11px] text-slate-500">
            Hover over <code>••••••</code> to inspect each <code>euint64</code> handle.
            Only the startup or pool owner holds ACL rights to decrypt totals.
          </p>
        </div>

        {/* Encrypted Revenue Deposit Card */}
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl space-y-5">
          <div className="flex items-center space-x-2">
            <Upload className="w-5 h-5 text-brand-400" />
            <h2 className="text-lg font-bold text-white">Deposit Encrypted Revenue</h2>
          </div>
          <p className="text-xs text-slate-400">
            Encrypts gross merchant revenue client-side and calls{' '}
            <code>depositRevenue(bytes32, bytes)</code> on BSC Testnet. The pool pulls
            only the revenue-share slice.
          </p>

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
                  : 'Authorize pool as ERC-7984 operator to pull cUSDC'}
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
              Gross Revenue Amount (cUSDC)
            </label>
            <input
              type="number"
              min="0"
              step="any"
              value={grossRevenue}
              onChange={(e) => setGrossRevenue(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2.5 text-white font-mono text-sm focus:outline-none focus:border-brand-500"
              placeholder="20000"
            />
          </div>

          <div className="p-3.5 rounded-lg bg-slate-800/50 border border-slate-700/60 space-y-1.5 text-xs">
            <div className="flex justify-between text-slate-400">
              <span>Revenue Share Slice ({(shareBps / 100).toFixed(2)}%):</span>
              <span className="font-mono text-slate-200">
                ${estimatedShare.toLocaleString(undefined, { maximumFractionDigits: 2 })}
              </span>
            </div>
            <div className="flex justify-between text-slate-400">
              <span>Servicing Fee ({(servicingBps / 100).toFixed(2)}%):</span>
              <span className="font-mono text-slate-200">
                ${estimatedFee.toLocaleString(undefined, { maximumFractionDigits: 2 })}
              </span>
            </div>
            <div className="flex justify-between text-emerald-400 font-semibold border-t border-slate-700/60 pt-1.5">
              <span>Est. Net Royalty Distributed:</span>
              <span className="font-mono">
                $
                {estimatedNetRoyalty.toLocaleString(undefined, {
                  maximumFractionDigits: 2,
                })}
              </span>
            </div>
          </div>

          <button
            type="button"
            onClick={handleDepositRevenue}
            disabled={
              !isConnected ||
              !poolConfigured ||
              poolState !== 1 ||
              !isOperator ||
              isBusy
            }
            className="w-full inline-flex justify-center items-center space-x-2 py-3 rounded-lg bg-brand-500 hover:bg-brand-600 disabled:bg-slate-800 disabled:text-slate-600 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/10 active:scale-95"
          >
            <Upload className="w-4 h-4" />
            <span>
              {isEncrypting
                ? 'Encrypting Revenue (Zama fhEVM)...'
                : isConfirming
                ? 'Confirming on BSC Testnet...'
                : 'Encrypt & Deposit Revenue'}
            </span>
          </button>
        </div>
      </div>

      {/* Underwriting Qualification Tool */}
      <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl space-y-6">
        <div className="flex items-center space-x-2">
          <Calculator className="w-5 h-5 text-brand-400" />
          <h2 className="text-lg font-bold text-white">Stripe Automated Underwriter</h2>
        </div>
        <p className="text-xs text-slate-400">
          Algorithmic underwriting engine parameters mirrored from the Go backend service.
        </p>

        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Monthly Recurring Revenue (MRR)
            </label>
            <div className="relative">
              <span className="absolute left-3 top-2.5 text-xs text-slate-400">$</span>
              <input
                type="number"
                value={mrr}
                onChange={(e) => setMrr(e.target.value)}
                className="w-full bg-slate-800 border border-slate-700 rounded-lg pl-7 pr-4 py-2 text-white font-mono text-sm focus:outline-none focus:border-brand-500"
              />
            </div>
            <span className="text-[11px] text-slate-500 mt-1 block">
              Minimum requirement: $5,000/mo
            </span>
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Monthly Logo / Revenue Churn (%)
            </label>
            <input
              type="number"
              step="0.1"
              value={churnRate}
              onChange={(e) => setChurnRate(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-4 py-2 text-white font-mono text-sm focus:outline-none focus:border-brand-500"
            />
            <span className="text-[11px] text-slate-500 mt-1 block">
              Maximum threshold: 8.0%
            </span>
          </div>
        </div>

        <div
          className={`p-4 rounded-xl border ${
            isEligible
              ? 'bg-emerald-950/20 border-emerald-500/30'
              : 'bg-red-950/20 border-red-500/30'
          }`}
        >
          <div className="flex items-center space-x-2">
            {isEligible ? (
              <>
                <CheckCircle className="w-5 h-5 text-emerald-400" />
                <span className="text-sm font-bold text-emerald-400">
                  Deal Qualified
                </span>
              </>
            ) : (
              <>
                <XCircle className="w-5 h-5 text-red-400" />
                <span className="text-sm font-bold text-red-400">
                  Underwriting Criteria Not Met
                </span>
              </>
            )}
          </div>
          {isEligible ? (
            <div className="mt-3 text-xs text-slate-300 space-y-1">
              <p>
                Eligible for up to <strong>3x MRR</strong> with a protocol ceiling of
                $250k.
              </p>
              <p className="text-lg font-bold font-mono text-brand-400 mt-2">
                Recommended Max Facility: ${maxOffer.toLocaleString()} cUSDC
              </p>
            </div>
          ) : (
            <p className="mt-2 text-xs text-slate-400">
              Startups must maintain at least $5,000 MRR and under 8.0% monthly churn.
            </p>
          )}
        </div>
      </div>

      {/* Pool Creation Wizard */}
      <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl">
        <h2 className="text-lg font-bold text-white flex items-center space-x-2">
          <PlusCircle className="w-5 h-5 text-brand-400" />
          <span>Deploy New Confidential RBF Pool</span>
        </h2>
        <p className="text-xs text-slate-400 mt-1">
          Deploys a new <code>ConfidentialRBFPool</code> via{' '}
          <code>ConfidentialRBFPoolFactory.sol</code> on BSC Testnet (fixed 1.30x cap).
        </p>

        <form
          onSubmit={handleCreatePool}
          className="mt-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5"
        >
          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Oracle Address
            </label>
            <input
              type="text"
              value={oracleAddress}
              onChange={(e) => setOracleAddress(e.target.value)}
              placeholder={address || '0x...'}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-xs"
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Funding Goal (cUSDC)
            </label>
            <input
              type="number"
              value={fundingGoal}
              onChange={(e) => setFundingGoal(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Revenue Share (%)
            </label>
            <input
              type="number"
              min="0.01"
              max="100"
              step="0.01"
              value={revenueSharePct}
              onChange={(e) => setRevenueSharePct(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Origination Fee (%)
            </label>
            <input
              type="number"
              min="0"
              max="99.99"
              step="0.01"
              value={originationFeePct}
              onChange={(e) => setOriginationFeePct(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">
              Servicing Fee (%)
            </label>
            <input
              type="number"
              min="0"
              max="99.99"
              step="0.01"
              value={servicingFeePct}
              onChange={(e) => setServicingFeePct(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div className="flex items-end">
            <button
              type="submit"
              disabled={!isConnected || !factoryConfigured || isBusy}
              className="w-full py-2.5 rounded-lg bg-brand-500 hover:bg-brand-600 disabled:bg-slate-800 disabled:text-slate-500 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/20 active:scale-95"
            >
              {isConfirming
                ? 'Deploying on BSC Testnet...'
                : 'Deploy Confidential Pool'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
