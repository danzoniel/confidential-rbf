import React, { useState } from 'react';
import { useAccount, useReadContract, useWriteContract, useWaitForTransactionReceipt } from 'wagmi';
import { parseUnits, formatUnits } from 'viem';
import { 
  Building2, 
  Calculator, 
  ArrowDownToLine, 
  CheckCircle, 
  XCircle, 
  PlusCircle,
  Coins
} from 'lucide-react';
import { CONTRACT_ADDRESSES, FACTORY_ABI, RBF_POOL_ABI } from '../config/contracts';

interface StartupViewProps {
  onPoolCreated: () => void;
  selectedPool: `0x${string}`;
}

export const StartupView: React.FC<StartupViewProps> = ({ onPoolCreated, selectedPool }) => {
  const { address, isConnected } = useAccount();

  // Underwriting calculator state
  const [mrr, setMrr] = useState('25000');
  const [churnRate, setChurnRate] = useState('3.5');

  // Pool creation wizard state
  const [tokenName, setTokenName] = useState('Acme SaaS RBF');
  const [tokenSymbol, setTokenSymbol] = useState('aSAAS');
  const [fundingGoal, setFundingGoal] = useState('75000');
  const [capMultiple, setCapMultiple] = useState('1.30');
  const [durationDays, setDurationDays] = useState('90');

  // Drawdown state from currently selected pool
  const { data: unlockedFunds, refetch: refetchUnlocked } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'unlockedFunds',
  });

  const { data: claimedFunds, refetch: refetchClaimed } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'claimedStartupFunds',
  });

  const { data: startupAddress } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'startup',
  });

  const { writeContract, data: txHash, isPending } = useWriteContract();
  const { isLoading: isConfirming, isSuccess: isConfirmed } = useWaitForTransactionReceipt({ hash: txHash });

  React.useEffect(() => {
    if (isConfirmed) {
      refetchUnlocked();
      refetchClaimed();
      onPoolCreated();
    }
  }, [isConfirmed]);

  // Algorithmic Underwriting Rules (matching engine/internal/stripe/analytics.go)
  const mrrVal = Number(mrr) || 0;
  const churnVal = Number(churnRate) || 0;
  const isEligible = mrrVal >= 5000 && churnVal <= 8.0;
  const maxOffer = Math.min(250000, mrrVal * 3);

  const unlockedNum = unlockedFunds ? Number(formatUnits(unlockedFunds, 6)) : 0;
  const claimedNum = claimedFunds ? Number(formatUnits(claimedFunds, 6)) : 0;
  const availableDrawdown = Math.max(0, unlockedNum - claimedNum);

  const handleWithdrawFunds = () => {
    writeContract({
      address: selectedPool,
      abi: RBF_POOL_ABI,
      functionName: 'withdrawUnlockedFunds',
    });
  };

  const handleCreatePool = (e: React.FormEvent) => {
    e.preventDefault();
    if (!address) return;

    const goalUnits = parseUnits(fundingGoal, 6);
    const durationSeconds = BigInt(Number(durationDays) * 86400);
    const capMultipleBps = BigInt(Math.round(Number(capMultiple) * 10000));

    writeContract({
      address: CONTRACT_ADDRESSES.FACTORY,
      abi: FACTORY_ABI,
      functionName: 'createPool',
      args: [
        tokenName,
        tokenSymbol,
        address, // startup wallet address
        goalUnits,
        durationSeconds,
        capMultipleBps,
        BigInt(400), // 4% origination fee
        BigInt(300), // 3% default fund
        BigInt(100), // 1% servicing fee
      ],
    });
  };

  return (
    <div className="space-y-8">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold text-white tracking-tight flex items-center space-x-2">
          <Building2 className="w-6 h-6 text-brand-400" />
          <span>Startup Founder Portal</span>
        </h1>
        <p className="text-sm text-slate-400 mt-1">
          Qualify your revenue, launch non-dilutive financing pools, and withdraw unlocked capital.
        </p>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-8">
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
              <span className="text-[11px] text-slate-500 mt-1 block">Minimum requirement: $5,000/mo</span>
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
              <span className="text-[11px] text-slate-500 mt-1 block">Maximum threshold: 8.0%</span>
            </div>
          </div>

          <div className={`p-4 rounded-xl border ${isEligible ? 'bg-emerald-950/20 border-emerald-500/30' : 'bg-red-950/20 border-red-500/30'}`}>
            <div className="flex items-center space-x-2">
              {isEligible ? (
                <>
                  <CheckCircle className="w-5 h-5 text-emerald-400" />
                  <span className="text-sm font-bold text-emerald-400">Deal Qualified</span>
                </>
              ) : (
                <>
                  <XCircle className="w-5 h-5 text-red-400" />
                  <span className="text-sm font-bold text-red-400">Underwriting Criteria Not Met</span>
                </>
              )}
            </div>
            {isEligible ? (
              <div className="mt-3 text-xs text-slate-300 space-y-1">
                <p>Eligible for up to <strong>3x MRR</strong> with a protocol ceiling of $250k.</p>
                <p className="text-lg font-bold font-mono text-brand-400 mt-2">
                  Recommended Max Facility: ${maxOffer.toLocaleString()} USDC
                </p>
              </div>
            ) : (
              <p className="mt-2 text-xs text-slate-400">
                Startups must maintain at least $5,000 MRR and under 8.0% monthly churn to protect investor default pools.
              </p>
            )}
          </div>
        </div>

        {/* Startup Capital Drawdown Card */}
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl space-y-6">
          <div className="flex items-center space-x-2">
            <Coins className="w-5 h-5 text-brand-400" />
            <h2 className="text-lg font-bold text-white">Startup Capital Drawdown</h2>
          </div>
          <p className="text-xs text-slate-400">
            Tranches unlocked by platform admins upon milestone verification.
          </p>

          <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-700/60 space-y-3">
            <div className="flex justify-between items-center text-sm">
              <span className="text-slate-400">Total Unlocked Allocation</span>
              <span className="text-white font-mono font-bold">${unlockedNum.toLocaleString()} USDC</span>
            </div>
            <div className="flex justify-between items-center text-sm">
              <span className="text-slate-400">Previously Claimed</span>
              <span className="text-slate-300 font-mono">${claimedNum.toLocaleString()} USDC</span>
            </div>
            <div className="border-t border-slate-700/60 pt-2 flex justify-between items-center">
              <span className="text-xs font-semibold text-brand-400">Available to Withdraw Now</span>
              <span className="text-xl font-bold font-mono text-emerald-400">
                ${availableDrawdown.toLocaleString()} USDC
              </span>
            </div>
          </div>

          <div className="text-xs text-slate-400">
            Startup Recipient: <span className="font-mono text-slate-300">{startupAddress || '0x7099...79C8'}</span>
          </div>

          <button
            onClick={handleWithdrawFunds}
            disabled={!isConnected || isPending || isConfirming || availableDrawdown <= 0}
            className="w-full inline-flex justify-center items-center space-x-2 py-3 rounded-lg bg-brand-500 hover:bg-brand-600 disabled:bg-slate-800 disabled:text-slate-600 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/10 active:scale-95"
          >
            <ArrowDownToLine className="w-4 h-4" />
            <span>Withdraw Available Funds</span>
          </button>
        </div>
      </div>

      {/* Pool Creation Wizard */}
      <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl">
        <h2 className="text-lg font-bold text-white flex items-center space-x-2">
          <PlusCircle className="w-5 h-5 text-brand-400" />
          <span>Deploy New RBF Pool (Factory)</span>
        </h2>
        <p className="text-xs text-slate-400 mt-1">
          Deploys an independent ERC-20 revenue debt contract via <code>RBFPoolFactory.sol</code>.
        </p>

        <form onSubmit={handleCreatePool} className="mt-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5">
          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">Token Name</label>
            <input
              type="text"
              value={tokenName}
              onChange={(e) => setTokenName(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white text-sm"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">Token Symbol</label>
            <input
              type="text"
              value={tokenSymbol}
              onChange={(e) => setTokenSymbol(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white text-sm uppercase"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">Funding Goal (USDC)</label>
            <input
              type="number"
              value={fundingGoal}
              onChange={(e) => setFundingGoal(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">Repayment Cap Multiple</label>
            <input
              type="number"
              step="0.05"
              value={capMultiple}
              onChange={(e) => setCapMultiple(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
            <span className="text-[11px] text-slate-500">e.g. 1.30x = 30% total yield</span>
          </div>

          <div>
            <label className="text-xs font-medium text-slate-300 block mb-1">Campaign Duration (Days)</label>
            <input
              type="number"
              value={durationDays}
              onChange={(e) => setDurationDays(e.target.value)}
              className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-sm"
              required
            />
          </div>

          <div className="sm:col-span-2 lg:col-span-1 flex items-end">
            <button
              type="submit"
              disabled={!isConnected || isPending || isConfirming}
              className="w-full py-2.5 rounded-lg bg-brand-500 hover:bg-brand-600 disabled:bg-slate-800 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/20 active:scale-95"
            >
              {isConfirming ? 'Deploying on Anvil...' : 'Deploy RBF Pool'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};
