import React from 'react';
import { useReadContract } from 'wagmi';
import { formatUnits } from 'viem';
import { ShieldCheck, Lock, ExternalLink } from 'lucide-react';
import { CONTRACT_ADDRESSES, DEFAULT_POOL_ABI } from '../config/contracts';

export const AdminView: React.FC = () => {
  const { data: reserve, refetch: refetchReserve } = useReadContract({
    address: CONTRACT_ADDRESSES.DEFAULT_POOL,
    abi: DEFAULT_POOL_ABI,
    functionName: 'totalReserve',
  });

  const reserveNum = reserve ? Number(formatUnits(reserve, 6)) : 0;

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white tracking-tight flex items-center space-x-2">
          <ShieldCheck className="w-6 h-6 text-brand-400" />
          <span>Protocol Safety Reserve (DefaultPool)</span>
        </h1>
        <p className="text-sm text-slate-400 mt-1">
          Accumulated bad-debt reserve funded automatically by 3.0% of every activated financing deal.
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">Total Reserve Balance</span>
          <span className="text-3xl font-bold font-mono text-emerald-400 mt-2 block">
            ${reserveNum.toLocaleString(undefined, { minimumFractionDigits: 2 })} USDC
          </span>
          <span className="text-xs text-slate-500 mt-2 block">
            Held in DefaultPool.sol on Anvil
          </span>
        </div>

        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">Default Inflow Split</span>
          <span className="text-3xl font-bold font-mono text-white mt-2 block">
            300 BPS
          </span>
          <span className="text-xs text-slate-500 mt-2 block">
            3% allocated from every 100% filled deal
          </span>
        </div>

        <div className="p-6 rounded-xl bg-navy-900 border border-slate-800 shadow-xl">
          <span className="text-xs text-slate-400 font-medium block">Governance Authority</span>
          <span className="text-sm font-mono text-slate-300 mt-3 block truncate">
            {CONTRACT_ADDRESSES.DEFAULT_POOL}
          </span>
          <span className="text-xs text-brand-400 mt-2 block">
            Only protocol admin can trigger loss compensation
          </span>
        </div>
      </div>

      {/* Architecture Card */}
      <div className="rounded-xl bg-navy-900/60 border border-slate-800 p-6 space-y-4">
        <h2 className="text-base font-bold text-white flex items-center space-x-2">
          <Lock className="w-4 h-4 text-brand-400" />
          <span>How Bad Debt Backstopping Works</span>
        </h2>
        <p className="text-xs text-slate-400 leading-relaxed">
          If a funded SaaS startup experiences severe distress or bankruptcy before fulfilling its repayment multiple, the platform administrator can declare the pool in default via <code>declareDefault()</code>. The DefaultPool contract then compensates senior token holders pro-rata from this collected reserve pool.
        </p>
      </div>
    </div>
  );
};

