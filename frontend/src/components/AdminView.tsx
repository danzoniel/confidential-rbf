import React, { useState } from 'react';
import {
  useAccount,
  useReadContract,
  useWriteContract,
  useWaitForTransactionReceipt,
} from 'wagmi';
import { formatUnits } from 'viem';
import {
  ShieldCheck,
  Lock,
  Unlock,
  KeyRound,
  CheckCircle2,
  PlayCircle,
  AlertTriangle,
} from 'lucide-react';
import {
  CONTRACT_ADDRESSES,
  ConfidentialRBFPoolABI,
  isConfiguredAddress,
} from '../config/contracts';
import { useFhevm } from '../hooks/useFhevm';

const POOL_STATES = ['Funding', 'Active', 'Completed'] as const;
const ZERO_HANDLE =
  '0x0000000000000000000000000000000000000000000000000000000000000000' as `0x${string}`;

interface AdminViewProps {
  selectedPool: `0x${string}`;
}

export const AdminView: React.FC<AdminViewProps> = ({ selectedPool }) => {
  const { address, isConnected } = useAccount();
  const fhevm = useFhevm();
  const poolConfigured = isConfiguredAddress(selectedPool);

  const [decryptedTotals, setDecryptedTotals] = useState<Record<string, bigint>>({});
  const [isDecrypting, setIsDecrypting] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [actionSuccess, setActionSuccess] = useState<string | null>(null);

  const { data: poolState, refetch: refetchState } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'state',
    query: { enabled: poolConfigured },
  });

  const { data: fundingGoal } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'fundingGoal',
    query: { enabled: poolConfigured },
  });

  const { data: poolTotals, refetch: refetchTotals } = useReadContract({
    address: selectedPool,
    abi: ConfidentialRBFPoolABI,
    functionName: 'getPoolTotals',
    query: { enabled: poolConfigured },
  });

  const { writeContractAsync, data: txHash, isPending } = useWriteContract();
  const { isLoading: isConfirming, isSuccess: isConfirmed } =
    useWaitForTransactionReceipt({ hash: txHash });

  React.useEffect(() => {
    setDecryptedTotals({});
    setActionError(null);
    setActionSuccess(null);
  }, [selectedPool, address]);

  React.useEffect(() => {
    if (isConfirmed) {
      refetchState();
      refetchTotals();
    }
  }, [isConfirmed, refetchState, refetchTotals]);

  const stateIndex = typeof poolState === 'number' ? poolState : Number(poolState ?? 0);
  const stateLabel = POOL_STATES[stateIndex] ?? 'Unknown';
  const totalPrincipalHandle = poolTotals?.[0] as `0x${string}` | undefined;
  const totalRepaidHandle = poolTotals?.[1] as `0x${string}` | undefined;

  const handleDecryptTotals = async () => {
    if (!poolConfigured || !isConnected || !poolTotals) return;
    setActionError(null);
    setIsDecrypting(true);
    try {
      const handles = [poolTotals[0], poolTotals[1]].filter(
        (h): h is `0x${string}` => Boolean(h && h !== ZERO_HANDLE),
      );
      const decrypted = await fhevm.decryptUserHandles(selectedPool, handles);
      const next: Record<string, bigint> = {};
      for (const [k, v] of Object.entries(decrypted)) {
        if (typeof v === 'bigint') next[k] = v;
      }
      setDecryptedTotals(next);
    } catch (err: unknown) {
      setActionError(
        err instanceof Error ? err.message : 'EIP-712 decryption failed (admin ACL required).',
      );
    } finally {
      setIsDecrypting(false);
    }
  };

  const handleActivatePool = async () => {
    setActionError(null);
    setActionSuccess(null);
    try {
      await writeContractAsync({
        address: selectedPool,
        abi: ConfidentialRBFPoolABI,
        functionName: 'activatePool',
      });
      setActionSuccess('Submitted activatePool() transaction.');
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'activatePool() failed.');
    }
  };

  const handleCompletePool = async () => {
    setActionError(null);
    setActionSuccess(null);
    try {
      await writeContractAsync({
        address: selectedPool,
        abi: ConfidentialRBFPoolABI,
        functionName: 'completePool',
      });
      setActionSuccess('Submitted completePool() transaction.');
    } catch (err: unknown) {
      setActionError(err instanceof Error ? err.message : 'completePool() failed.');
    }
  };

  const renderAmount = (handle?: `0x${string}`) => {
    if (handle && decryptedTotals[handle] !== undefined) {
      return `${Number(formatUnits(decryptedTotals[handle], 6)).toLocaleString(undefined, {
        minimumFractionDigits: 2,
        maximumFractionDigits: 6,
      })} cUSDC`;
    }
    return '••••••';
  };

  return (
    <div className="space-y-8">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold text-white tracking-tight flex items-center space-x-2">
            <ShieldCheck className="w-6 h-6 text-brand-400" />
            <span>Pool Admin &amp; FHE Audit</span>
          </h1>
          <p className="text-sm text-slate-400 mt-1">
            Administer pool lifecycle transitions and decrypt authorized pool-level totals via EIP-712.
          </p>
        </div>

        {poolConfigured && isConnected && (
          <button
            onClick={handleDecryptTotals}
            disabled={isDecrypting || fhevm.isInitializing}
            className="inline-flex items-center space-x-2 px-4 py-2 rounded-lg bg-brand-500/15 hover:bg-brand-500/25 border border-brand-500/40 text-brand-300 text-sm font-medium transition disabled:opacity-50"
          >
            <KeyRound className="w-4 h-4" />
            <span>{isDecrypting ? 'Decrypting...' : 'Decrypt Pool Totals (EIP-712)'}</span>
          </button>
        )}
      </div>

      {!poolConfigured && (
        <div className="p-4 rounded-xl bg-amber-500/10 border border-amber-500/30 text-amber-300 text-sm flex items-center space-x-2">
          <AlertTriangle className="w-4 h-4 shrink-0" />
          <span>
            No pool address configured. Set <code>VITE_DEFAULT_POOL_ADDRESS</code> or{' '}
            <code>VITE_FACTORY_ADDRESS</code> in <code>frontend/.env</code>.
          </span>
        </div>
      )}

      {actionError && (
        <div className="p-4 rounded-xl bg-red-500/10 border border-red-500/30 text-red-300 text-sm">
          {actionError}
        </div>
      )}

      {actionSuccess && (
        <div className="p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/30 text-emerald-300 text-sm flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 shrink-0" />
          <span>{actionSuccess}</span>
        </div>
      )}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">Pool Status &amp; Goal</span>
          <span className="text-2xl font-bold font-mono text-white mt-2 block">{stateLabel}</span>
          <span className="text-xs text-slate-500 mt-2 block">
            Public Goal:{' '}
            {fundingGoal !== undefined
              ? `${Number(formatUnits(fundingGoal, 6)).toLocaleString()} cUSDC`
              : '—'}
          </span>
        </div>

        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">
            Encrypted Total Principal
          </span>
          <span
            className="text-2xl font-bold font-mono text-emerald-400 mt-2 flex items-center space-x-2"
            title={totalPrincipalHandle ? `Handle: ${totalPrincipalHandle}` : undefined}
          >
            <span>{renderAmount(totalPrincipalHandle)}</span>
            {totalPrincipalHandle && decryptedTotals[totalPrincipalHandle] === undefined ? (
              <Lock className="w-4 h-4 text-slate-500" />
            ) : (
              <Unlock className="w-4 h-4 text-emerald-500" />
            )}
          </span>
          <span className="text-xs text-slate-500 mt-2 block font-mono truncate">
            {totalPrincipalHandle ?? 'No handle yet'}
          </span>
        </div>

        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">Encrypted Total Repaid</span>
          <span
            className="text-2xl font-bold font-mono text-brand-400 mt-2 flex items-center space-x-2"
            title={totalRepaidHandle ? `Handle: ${totalRepaidHandle}` : undefined}
          >
            <span>{renderAmount(totalRepaidHandle)}</span>
            {totalRepaidHandle && decryptedTotals[totalRepaidHandle] === undefined ? (
              <Lock className="w-4 h-4 text-slate-500" />
            ) : (
              <Unlock className="w-4 h-4 text-brand-500" />
            )}
          </span>
          <span className="text-xs text-slate-500 mt-2 block font-mono truncate">
            {totalRepaidHandle ?? 'No handle yet'}
          </span>
        </div>
      </div>

      {poolConfigured && (
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h2 className="text-base font-bold text-white">Pool Lifecycle Controls (Owner Only)</h2>
            <p className="text-xs text-slate-400 mt-1 font-mono">
              Pool: {selectedPool} &bull; Factory: {CONTRACT_ADDRESSES.FACTORY}
            </p>
          </div>
          <div className="flex items-center space-x-3">
            <button
              onClick={handleActivatePool}
              disabled={!isConnected || stateIndex !== 0 || isPending || isConfirming}
              className="inline-flex items-center space-x-2 px-4 py-2 rounded-lg bg-emerald-500 hover:bg-emerald-600 text-navy-950 font-semibold text-sm transition disabled:opacity-40"
            >
              <PlayCircle className="w-4 h-4" />
              <span>Activate Pool</span>
            </button>
            <button
              onClick={handleCompletePool}
              disabled={!isConnected || stateIndex !== 1 || isPending || isConfirming}
              className="inline-flex items-center space-x-2 px-4 py-2 rounded-lg bg-brand-500 hover:bg-brand-600 text-navy-950 font-semibold text-sm transition disabled:opacity-40"
            >
              <CheckCircle2 className="w-4 h-4" />
              <span>Complete Pool</span>
            </button>
          </div>
        </div>
      )}

      <div className="rounded-xl bg-navy-900/60 border border-slate-800 p-6 space-y-3">
        <h2 className="text-base font-bold text-white flex items-center space-x-2">
          <Lock className="w-4 h-4 text-brand-400" />
          <span>Zama FHE ACL Isolation Guarantee</span>
        </h2>
        <p className="text-xs text-slate-400 leading-relaxed">
          Pool admins (<code>owner()</code>) and the startup borrower receive <code>FHE.allow</code>{' '}
          only for aggregate pool handles (<code>_totalEncryptedPrincipal</code> and{' '}
          <code>_totalEncryptedRepaid</code>). Individual investor positions (<code>principal</code>
          , <code>capAmount</code>, <code>claimableYield</code>, <code>claimedYield</code>) remain
          strictly isolated to each investor&apos;s own wallet.
        </p>
      </div>
    </div>
  );
};
