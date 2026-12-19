import React, { useState } from 'react';
import { useAccount, useReadContract, useWriteContract, useWaitForTransactionReceipt } from 'wagmi';
import { formatUnits, parseUnits } from 'viem';
import { 
  TrendingUp, 
  DollarSign, 
  Award, 
  Flame, 
  RefreshCw,
  CheckCircle2,
  Clock,
  Layers,
  Send,
  Sparkles,
  Target,
  ArrowUpRight,
  Percent,
  AlertTriangle,
  AlertCircle
} from 'lucide-react';
import { CONTRACT_ADDRESSES, RBF_POOL_ABI, ERC20_ABI, FACTORY_ABI } from '../config/contracts';

const POOL_STATES = ['Funding', 'Active', 'Completed', 'Failed', 'Defaulted'];

interface InvestorViewProps {
  selectedPool: `0x${string}`;
  onSelectPool: (pool: `0x${string}`) => void;
  availablePools: `0x${string}`[];
  onRefreshPools: () => void;
}

export const InvestorView: React.FC<InvestorViewProps> = ({
  selectedPool,
  onSelectPool,
  availablePools,
  onRefreshPools
}) => {
  const { address, isConnected } = useAccount();
  const [investAmount, setInvestAmount] = useState('1000');

  // Webhook Simulator State inside UI
  const [simTargetPool, setSimTargetPool] = useState<string>('');
  const [simCents, setSimCents] = useState('2000000'); // $20k
  const [simStatus, setSimStatus] = useState<string | null>(null);
  const [isSimulating, setIsSimulating] = useState(false);

  const effectiveSimPool = (simTargetPool || selectedPool) as `0x${string}`;

  // Contract state reads from currently selected pool
  const { data: poolName, refetch: refetchName } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'name',
  });

  const { data: poolSymbol, refetch: refetchSymbol } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'symbol',
  });

  const { data: stateIndex, refetch: refetchState } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'state',
  });

  const { data: fundingGoal, refetch: refetchGoal } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'fundingGoal',
  });

  const { data: totalFunded, refetch: refetchFunded } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'totalFunded',
  });

  const { data: repaymentCap, refetch: refetchCap } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'repaymentCap',
  });

  const { data: totalRepaid, refetch: refetchRepaid } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'totalRepaid',
  });

  const { data: userTokens, refetch: refetchUserTokens } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'balanceOf',
    args: address ? [address] : undefined,
  });

  const { data: pendingRoyalty, refetch: refetchPending } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'getPendingRoyalty',
    args: address ? [address] : undefined,
  });

  const { data: allowance, refetch: refetchAllowance } = useReadContract({
    address: CONTRACT_ADDRESSES.USDC,
    abi: ERC20_ABI,
    functionName: 'allowance',
    args: address ? [address, selectedPool] : undefined,
  });

  const { data: deadline, refetch: refetchDeadline } = useReadContract({
    address: selectedPool,
    abi: RBF_POOL_ABI,
    functionName: 'deadline',
  });

  const { data: usdcBalance, refetch: refetchUsdcBalance } = useReadContract({
    address: CONTRACT_ADDRESSES.USDC,
    abi: ERC20_ABI,
    functionName: 'balanceOf',
    args: address ? [address] : undefined,
  });

  // Action error state for user feedback
  const [actionError, setActionError] = useState<string | null>(null);

  // Contract writes
  const { 
    writeContract, 
    writeContractAsync, 
    data: txHash, 
    isPending, 
    error: writeError, 
    reset: resetWrite 
  } = useWriteContract();
  const { 
    isLoading: isConfirming, 
    isSuccess: isConfirmed, 
    isError: isReceiptError, 
    error: receiptError 
  } = useWaitForTransactionReceipt({ hash: txHash });

  // Refresh data after transactions or pool switch
  const refreshAll = () => {
    refetchName();
    refetchSymbol();
    refetchState();
    refetchGoal();
    refetchFunded();
    refetchRepaid();
    refetchUserTokens();
    refetchPending();
    refetchAllowance();
    refetchDeadline();
    refetchUsdcBalance();
  };

  React.useEffect(() => {
    setActionError(null);
    refreshAll();
  }, [selectedPool, isConfirmed]);

  const stateStr = stateIndex !== undefined ? POOL_STATES[stateIndex] : 'Loading';
  const goalNum = fundingGoal ? Number(formatUnits(fundingGoal, 6)) : 100000;
  const fundedNum = totalFunded ? Number(formatUnits(totalFunded, 6)) : 0;
  const capNum = repaymentCap ? Number(formatUnits(repaymentCap, 6)) : 130000;
  const repaidNum = totalRepaid ? Number(formatUnits(totalRepaid, 6)) : 0;
  const remainingToFund = Math.max(0, goalNum - fundedNum);

  const fundedPercent = Math.min(100, (fundedNum / (goalNum || 1)) * 100);
  const repaidPercent = Math.min(100, (repaidNum / (capNum || 1)) * 100);

  const pendingRoyaltyStr = pendingRoyalty ? formatUnits(pendingRoyalty, 6) : '0';
  const userTokensStr = userTokens ? formatUnits(userTokens, 6) : '0';
  const userTokensNum = Number(userTokensStr);
  const pendingRoyaltyNum = Number(pendingRoyaltyStr);

  // Return & Payback Calculations based specifically on this contract
  const capMultiple = goalNum > 0 ? (capNum / goalNum) : 1.30;
  const capBps = goalNum > 0 ? Math.round((capNum / goalNum) * 10000) : 13000;
  const netRoiPercent = (capMultiple - 1) * 100;
  const poolSharePercent = fundedNum > 0 
    ? (userTokensNum / fundedNum) * 100 
    : (goalNum > 0 ? (userTokensNum / goalNum) * 100 : 0);

  // Investor personal payout targets
  const userTargetCap = userTokensNum * capMultiple;
  const userNetProfitTarget = userTargetCap - userTokensNum;

  // Investor personal cumulative payback to date:
  const userTotalRepaidShare = repaidNum * (poolSharePercent / 100);
  const userPaybackPercent = userTargetCap > 0 ? Math.min(100, (userTotalRepaidShare / userTargetCap) * 100) : 0;
  const userRemainingToCap = Math.max(0, userTargetCap - userTotalRepaidShare);

  // Live calculator for deposit input
  const investInputVal = Number(investAmount) || 0;
  const investTargetReturn = investInputVal * capMultiple;
  const investNetProfit = investTargetReturn - investInputVal;

  const needsApproval = allowance !== undefined && parseUnits(investAmount || '0', 6) > allowance;

  const getFriendlyErrorMessage = (err: any): string => {
    if (!err) return 'Transaction failed. Please try again.';
    const rawMsg = err.shortMessage || err.details || err.message || '';
    if (rawMsg.includes('User rejected') || rawMsg.includes('User denied') || rawMsg.includes('rejected the request')) {
      return 'Transaction was rejected in your wallet.';
    }
    if (rawMsg.includes('Exceeds funding goal')) {
      return `Contribution exceeds remaining pool capacity. The maximum needed to close this pool is $${remainingToFund.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC.`;
    }
    if (rawMsg.includes('Pool not in funding')) {
      return 'This pool is no longer in the funding stage.';
    }
    if (rawMsg.includes('Deadline passed')) {
      return 'The funding deadline for this pool has passed.';
    }
    if (rawMsg.includes('Amount must be > 0')) {
      return 'Contribution amount must be greater than zero.';
    }
    if (rawMsg.includes('ERC20InsufficientBalance') || rawMsg.includes('transfer amount exceeds balance')) {
      return 'Insufficient USDC balance in your wallet to complete this contribution.';
    }
    if (rawMsg.includes('ERC20InsufficientAllowance') || rawMsg.includes('insufficient allowance')) {
      return 'USDC allowance is insufficient. Please approve USDC first.';
    }
    if (err.shortMessage) {
      return err.shortMessage;
    }
    return rawMsg ? rawMsg.split('\n')[0].slice(0, 180) : 'Transaction failed. Please check the contract requirements and try again.';
  };

  const displayError = actionError || (writeError ? getFriendlyErrorMessage(writeError) : null) || (receiptError ? getFriendlyErrorMessage(receiptError) : null);

  const handleApprove = async () => {
    setActionError(null);
    resetWrite();
    if (!isConnected) {
      setActionError('Please connect your Web3 wallet first.');
      return;
    }
    try {
      await writeContractAsync({
        address: CONTRACT_ADDRESSES.USDC,
        abi: ERC20_ABI,
        functionName: 'approve',
        args: [selectedPool, parseUnits('1000000', 6)],
      });
    } catch (err: any) {
      console.error('Approval failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleInvest = async () => {
    setActionError(null);
    resetWrite();

    if (!isConnected) {
      setActionError('Please connect your Web3 wallet first.');
      return;
    }
    if (stateIndex !== 0) {
      setActionError(`Cannot contribute: this pool is currently in "${stateStr}" state and is closed to new funding.`);
      return;
    }
    if (deadline && Number(deadline) <= Math.floor(Date.now() / 1000)) {
      setActionError('Cannot contribute: the funding deadline for this pool has expired.');
      return;
    }
    if (investInputVal <= 0) {
      setActionError('Please enter a valid contribution amount greater than 0 USDC.');
      return;
    }
    if (remainingToFund <= 0) {
      setActionError('This pool is already 100% funded! Crowdfunding is complete.');
      return;
    }
    if (investInputVal > remainingToFund) {
      setActionError(
        `Contribution of $${investInputVal.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC exceeds the remaining capacity ($${remainingToFund.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC) needed to close this pool. Please enter an amount up to $${remainingToFund.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC.`
      );
      return;
    }
    if (usdcBalance !== undefined && parseUnits(investAmount || '0', 6) > usdcBalance) {
      const balStr = Number(formatUnits(usdcBalance, 6)).toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 });
      setActionError(`Insufficient funds: your wallet holds $${balStr} USDC, which is less than the requested contribution of $${investInputVal.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC.`);
      return;
    }

    try {
      await writeContractAsync({
        address: selectedPool,
        abi: RBF_POOL_ABI,
        functionName: 'invest',
        args: [parseUnits(investAmount, 6)],
      });
    } catch (err: any) {
      console.error('Contribution failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleClaim = async () => {
    setActionError(null);
    resetWrite();
    try {
      await writeContractAsync({
        address: selectedPool,
        abi: RBF_POOL_ABI,
        functionName: 'claimRoyalty',
      });
    } catch (err: any) {
      console.error('Claim royalty failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  const handleFinalBurn = async () => {
    setActionError(null);
    resetWrite();
    try {
      await writeContractAsync({
        address: selectedPool,
        abi: RBF_POOL_ABI,
        functionName: 'claimFinalAndBurn',
      });
    } catch (err: any) {
      console.error('Final settlement failed:', err);
      setActionError(getFriendlyErrorMessage(err));
    }
  };

  // Simulate Stripe Webhook from browser directly to Oracle HTTP endpoint
  const handleSimulateWebhook = async () => {
    setIsSimulating(true);
    setSimStatus('Sending webhook to Oracle...');
    try {
      const targetPool = effectiveSimPool;
      const now = Math.floor(Date.now() / 1000);
      const amountPaid = parseInt(simCents, 10) || 2000000;
      const payload = JSON.stringify({
        id: `evt_test_${now}`,
        object: 'event',
        api_version: '2024-04-10',
        type: 'invoice.payment_succeeded',
        created: now,
        data: {
          object: {
            id: `in_test_${now}`,
            object: 'invoice',
            amount_paid: amountPaid,
            currency: 'usd',
            customer: targetPool,
            metadata: {
              pool_address: targetPool,
            },
            status: 'paid',
          },
        },
      });

      // Compute HMAC-SHA256 in browser Web Crypto API
      const secret = 'whsec_test_secret_for_local_testing';
      const enc = new TextEncoder();
      const key = await window.crypto.subtle.importKey(
        'raw',
        enc.encode(secret),
        { name: 'HMAC', hash: 'SHA-256' },
        false,
        ['sign']
      );
      const signedData = `${now}.${payload}`;
      const sigBuf = await window.crypto.subtle.sign('HMAC', key, enc.encode(signedData));
      const sigHex = Array.from(new Uint8Array(sigBuf))
        .map((b) => b.toString(16).padStart(2, '0'))
        .join('');
      const sigHeader = `t=${now},v1=${sigHex}`;

      const res = await fetch('http://localhost:8080/webhooks/stripe', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'Stripe-Signature': sigHeader,
        },
        body: payload,
      });

      if (res.ok) {
        setSimStatus(`Recorded $${(amountPaid / 100).toLocaleString()} revenue for pool ${targetPool.slice(0, 6)}...${targetPool.slice(-4)}! Oracle will settle on Anvil in ~5-10s.`);
        setTimeout(() => refreshAll(), 6000);
        setTimeout(() => refreshAll(), 11000);
      } else {
        const text = await res.text();
        setSimStatus(`Oracle Error: ${res.status} ${text}`);
      }
    } catch (err: any) {
      setSimStatus(`Failed to connect to Oracle: ${err.message}. Is go run cmd/oracle/main.go running?`);
    } finally {
      setIsSimulating(false);
    }
  };

  return (
    <div className="space-y-8">
      {/* Pool Selector & Quick Controls */}
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 p-4 rounded-xl bg-navy-900 border border-slate-800">
        <div className="flex items-center space-x-3">
          <Layers className="w-5 h-5 text-brand-400" />
          <span className="text-sm font-semibold text-white">Target Pool:</span>
          <select
            value={selectedPool}
            onChange={(e) => onSelectPool(e.target.value as `0x${string}`)}
            className="bg-slate-800 border border-slate-700 rounded-lg px-3 py-1.5 text-xs font-mono text-white focus:outline-none focus:border-brand-500"
          >
            {availablePools.map((addr, idx) => (
              <option key={addr} value={addr}>
                {addr === CONTRACT_ADDRESSES.DEMO_POOL
                  ? `[Primary Demo] ${addr.slice(0, 6)}...${addr.slice(-4)}`
                  : `Pool #${idx + 1} (${addr.slice(0, 6)}...${addr.slice(-4)})`}
              </option>
            ))}
          </select>
        </div>

        <div className="flex items-center space-x-2">
          <button
            onClick={() => {
              onRefreshPools();
              refreshAll();
            }}
            className="inline-flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-750 text-slate-300 text-xs font-medium border border-slate-700 transition"
          >
            <RefreshCw className="w-3.5 h-3.5 text-brand-400" />
            <span>Sync All Pools</span>
          </button>
        </div>
      </div>

      {/* Pool Header Overview */}
      <div className="relative overflow-hidden rounded-2xl bg-gradient-to-b from-slate-900 via-navy-900 to-navy-950 border border-slate-800 p-6 md:p-8">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <div className="flex items-center space-x-3">
              <h1 className="text-2xl md:text-3xl font-bold text-white tracking-tight">
                {poolName || 'Demo Startup RBF'}
              </h1>
              <span className="px-2.5 py-1 text-xs font-bold rounded-full bg-slate-800 border border-slate-700 text-slate-300">
                ${poolSymbol || 'dSTART'}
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
              Non-dilutive revenue financing contract. Investors receive pro-rata royalties from incoming Stripe revenue until the {capMultiple.toFixed(2)}x cap is reached.
            </p>
          </div>

          <div className="text-xs font-mono text-slate-400">
            Pool Address: <span className="text-slate-300">{selectedPool}</span>
          </div>
        </div>

        {/* Progress Grid */}
        <div className="mt-8 grid grid-cols-1 md:grid-cols-2 gap-6">
          {/* Funding Progress Card */}
          <div className="p-5 rounded-xl bg-slate-800/40 border border-slate-700/50 backdrop-blur">
            <div className="flex justify-between items-center text-sm">
              <span className="text-slate-400 font-medium">Crowdfunding Progress</span>
              <span className="text-white font-mono font-semibold">
                ${fundedNum.toLocaleString()} / ${goalNum.toLocaleString()} USDC
              </span>
            </div>
            <div className="mt-3 w-full bg-slate-700/40 rounded-full h-3 overflow-hidden">
              <div
                className="bg-gradient-to-r from-emerald-500 to-brand-400 h-3 rounded-full transition-all duration-500"
                style={{ width: `${fundedPercent}%` }}
              />
            </div>
            <div className="mt-2 flex justify-between text-xs text-slate-400">
              <span>{fundedPercent.toFixed(1)}% Funded</span>
              <span>Multiple: {capMultiple.toFixed(2)}x ({capBps.toLocaleString()} bps)</span>
            </div>
          </div>

          {/* Repayment Cap Progress Card */}
          <div className="p-5 rounded-xl bg-slate-800/40 border border-slate-700/50 backdrop-blur">
            <div className="flex justify-between items-center text-sm">
              <span className="text-slate-400 font-medium">Repayment Cap Payback</span>
              <span className="text-white font-mono font-semibold">
                ${repaidNum.toLocaleString(undefined, { minimumFractionDigits: 2 })} / ${capNum.toLocaleString()} USDC
              </span>
            </div>
            <div className="mt-3 w-full bg-slate-700/40 rounded-full h-3 overflow-hidden">
              <div
                className="bg-gradient-to-r from-blue-500 to-indigo-400 h-3 rounded-full transition-all duration-500"
                style={{ width: `${repaidPercent}%` }}
              />
            </div>
            <div className="mt-2 flex justify-between text-xs text-slate-400">
              <span>{repaidPercent.toFixed(2)}% Repaid to Date</span>
              <span>1% Servicing Fee Deducted</span>
            </div>
          </div>
        </div>
      </div>

      {/* Interactive Simulation & Actions Layout */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Investor Portfolio & Accrued Royalties */}
        <div className="lg:col-span-2 space-y-6">
          <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl">
            <h2 className="text-lg font-bold text-white flex items-center space-x-2">
              <Award className="w-5 h-5 text-brand-400" />
              <span>Your Investment & Yield Accumulator</span>
            </h2>

            {/* 4-Metric Investor KPI Grid */}
            <div className="mt-6 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Your Active Shares</span>
                <span className="text-xl font-bold font-mono text-white mt-1 block">
                  {userTokensNum.toLocaleString()} ${poolSymbol || 'dSTART'}
                </span>
                <span className="text-[11px] text-slate-500 mt-1 block">
                  {poolSharePercent.toFixed(1)}% of pool debt claim
                </span>
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Pending Royalties</span>
                <span className="text-xl font-bold font-mono text-emerald-400 mt-1 block">
                  ${pendingRoyaltyNum.toLocaleString(undefined, { minimumFractionDigits: 4, maximumFractionDigits: 4 })} USDC
                </span>
                <span className="text-[11px] text-slate-500 mt-1 block">
                  O(1) continuous dividend
                </span>
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Cap Multiple / ROI</span>
                <span className="text-xl font-bold font-mono text-brand-400 mt-1 block">
                  {capMultiple.toFixed(2)}x
                </span>
                <span className="text-[11px] text-brand-400/80 mt-1 block font-semibold">
                  +{netRoiPercent.toFixed(1)}% Fixed Net Return
                </span>
              </div>

              <div className="p-4 rounded-lg bg-slate-800/40 border border-slate-800">
                <span className="text-xs text-slate-400 block">Max Target Payout</span>
                <span className="text-xl font-bold font-mono text-indigo-300 mt-1 block">
                  ${userTargetCap.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC
                </span>
                <span className="text-[11px] text-slate-500 mt-1 block">
                  +${userNetProfitTarget.toLocaleString(undefined, { minimumFractionDigits: 2 })} pure profit
                </span>
              </div>
            </div>

            {/* Personal Payback Progress to Repayment Cap */}
            {userTokensNum > 0 && (
              <div className="mt-4 p-4 rounded-xl bg-slate-800/40 border border-slate-700/60 space-y-3">
                <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-1">
                  <div className="flex items-center space-x-2">
                    <Target className="w-4 h-4 text-brand-400" />
                    <span className="text-xs font-semibold text-white">Your Personal Payback & Return Progress</span>
                  </div>
                  <span className="text-xs font-mono text-emerald-400 font-bold">
                    ${userTotalRepaidShare.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} / ${userTargetCap.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC ({userPaybackPercent.toFixed(1)}% Recovered)
                  </span>
                </div>

                <div className="w-full bg-slate-900 rounded-full h-2.5 overflow-hidden border border-slate-800">
                  <div
                    className="bg-gradient-to-r from-brand-500 via-emerald-400 to-teal-300 h-2.5 rounded-full transition-all duration-500"
                    style={{ width: `${Math.min(100, Math.max(0, userPaybackPercent))}%` }}
                  />
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-3 gap-2 pt-1 text-[11px]">
                  <div className="text-slate-400">
                    Principal Invested: <span className="font-mono text-slate-200 font-semibold">${userTokensNum.toLocaleString()} USDC</span>
                  </div>
                  <div className="text-slate-400">
                    Target Net Profit: <span className="font-mono text-emerald-400 font-semibold">+${userNetProfitTarget.toLocaleString(undefined, { minimumFractionDigits: 2 })} USDC</span>
                  </div>
                  <div className="text-slate-400">
                    Remaining to Cap: <span className="font-mono text-indigo-300 font-semibold">${userRemainingToCap.toLocaleString(undefined, { minimumFractionDigits: 2 })} USDC</span>
                  </div>
                </div>
              </div>
            )}

            {Number(userTokensStr) === 0 && (
              <div className="mt-4 p-3.5 rounded-lg bg-amber-500/10 border border-amber-500/30 flex items-start space-x-2.5 text-xs text-amber-300">
                <Sparkles className="w-4 h-4 shrink-0 mt-0.5 text-amber-400" />
                <span>
                  You currently hold <strong>0 {poolSymbol || 'dSTART'}</strong> shares in this pool. Accrued royalties are distributed pro-rata to token holders. Click <strong>"Faucet (+10k)"</strong> in the top navbar to instantly receive 10,000 shares for testing!
                </span>
              </div>
            )}

            <div className="mt-6 flex flex-wrap gap-4">
              <button
                onClick={handleClaim}
                disabled={!isConnected || isPending || isConfirming || Number(pendingRoyaltyStr) <= 0}
                className="flex-1 min-w-[200px] inline-flex justify-center items-center space-x-2 px-5 py-3 rounded-lg bg-emerald-500 hover:bg-emerald-600 disabled:bg-slate-800 disabled:text-slate-600 text-navy-950 font-bold text-sm transition shadow-lg shadow-emerald-500/10 active:scale-95"
              >
                <DollarSign className="w-4 h-4" />
                <span>Claim Accrued Royalties</span>
              </button>

              {stateIndex === 2 && (
                <button
                  onClick={handleFinalBurn}
                  disabled={!isConnected || isPending || isConfirming || Number(userTokensStr) <= 0}
                  className="inline-flex justify-center items-center space-x-2 px-5 py-3 rounded-lg bg-indigo-500 hover:bg-indigo-600 text-white font-bold text-sm transition"
                >
                  <Flame className="w-4 h-4" />
                  <span>Claim Final Settlement & Burn</span>
                </button>
              )}
            </div>
          </div>

          {/* Interactive Webhook Simulator Directly on Screen */}
          <div className="rounded-xl bg-gradient-to-r from-purple-950/30 via-slate-900 to-indigo-950/30 border border-indigo-500/30 p-6 shadow-xl">
            <div className="flex items-center space-x-2">
              <Send className="w-5 h-5 text-indigo-400" />
              <h2 className="text-lg font-bold text-white">Simulate Live Stripe Revenue Payment</h2>
            </div>
            <p className="text-xs text-slate-400 mt-1">
              Simulates a startup customer invoice payment on Stripe. Sends an authentic HMAC-SHA256 signed webhook to the Oracle daemon on port 8080.
            </p>

            <div className="mt-4 flex flex-col md:flex-row gap-4 items-stretch md:items-end">
              <div className="w-full md:w-64">
                <label className="text-[11px] text-slate-400 block mb-1">Destination Pool</label>
                <select
                  value={effectiveSimPool}
                  onChange={(e) => setSimTargetPool(e.target.value)}
                  className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-xs focus:outline-none focus:border-indigo-500"
                >
                  {availablePools.map((addr, idx) => (
                    <option key={addr} value={addr}>
                      {addr === selectedPool
                        ? `(Current) ${addr === CONTRACT_ADDRESSES.DEMO_POOL ? 'Demo Pool' : `Pool #${idx + 1}`} (${addr.slice(0, 6)}...${addr.slice(-4)})`
                        : addr === CONTRACT_ADDRESSES.DEMO_POOL
                        ? `[Primary Demo] ${addr.slice(0, 6)}...${addr.slice(-4)}`
                        : `Pool #${idx + 1} (${addr.slice(0, 6)}...${addr.slice(-4)})`}
                    </option>
                  ))}
                </select>
              </div>

              <div className="w-full md:w-64">
                <label className="text-[11px] text-slate-400 block mb-1">Invoice Payment Amount</label>
                <select
                  value={simCents}
                  onChange={(e) => setSimCents(e.target.value)}
                  className="w-full bg-slate-800 border border-slate-700 rounded-lg px-3 py-2 text-white font-mono text-xs focus:outline-none focus:border-indigo-500"
                >
                  <option value="1000000">$10,000 Revenue ($500 Royalty)</option>
                  <option value="2000000">$20,000 Revenue ($1,000 Royalty)</option>
                  <option value="5000000">$50,000 Revenue ($2,500 Royalty)</option>
                  <option value="10000000">$100,000 Revenue ($5,000 Royalty)</option>
                </select>
              </div>

              <div className="w-full md:w-auto">
                <button
                  onClick={handleSimulateWebhook}
                  disabled={isSimulating}
                  className="w-full md:w-auto px-5 py-2 rounded-lg bg-indigo-500 hover:bg-indigo-600 disabled:opacity-50 text-white font-bold text-sm transition shadow-lg shadow-indigo-500/20 active:scale-95 flex items-center justify-center space-x-2"
                >
                  {isSimulating ? <Clock className="w-4 h-4 animate-spin" /> : <Send className="w-4 h-4" />}
                  <span>{isSimulating ? 'Sending...' : 'Trigger Stripe Webhook'}</span>
                </button>
              </div>
            </div>

            {simStatus && (
              <div className="mt-3 p-3 rounded-lg bg-slate-800/80 border border-slate-700 text-xs font-mono text-indigo-300">
                {simStatus}
              </div>
            )}
          </div>
        </div>

        {/* Invest / Contribute Form */}
        <div className="rounded-xl bg-navy-900 border border-slate-800 p-6 shadow-xl h-fit">
          <h2 className="text-lg font-bold text-white flex items-center space-x-2">
            <TrendingUp className="w-5 h-5 text-brand-400" />
            <span>Fund This Pool</span>
          </h2>
          <p className="text-xs text-slate-400 mt-1">
            Deposit USDC to fund the startup and receive yield tokens.
          </p>

          <div className="mt-6 space-y-4">
            <div>
              <label className="text-xs font-medium text-slate-300 flex justify-between items-center mb-1">
                <span>Aporte Amount (USDC)</span>
                {stateIndex === 0 && remainingToFund > 0 && (
                  <span className="text-[11px] text-slate-400">
                    Remaining capacity:{' '}
                    <button
                      type="button"
                      onClick={() => {
                        setInvestAmount(remainingToFund.toString());
                        setActionError(null);
                      }}
                      className="text-brand-400 hover:text-brand-300 font-mono font-medium underline"
                    >
                      ${remainingToFund.toLocaleString()} USDC
                    </button>
                  </span>
                )}
              </label>
              <div className="relative">
                <input
                  type="number"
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
                  USDC
                </span>
              </div>

              {/* Real-time warning if amount exceeds remaining funding goal */}
              {stateIndex === 0 && investInputVal > remainingToFund && (
                <div className="mt-2.5 p-3 rounded-lg bg-red-950/40 border border-red-500/40 text-xs text-red-300 flex items-start space-x-2">
                  <AlertTriangle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
                  <div className="flex-1">
                    <span className="font-semibold block text-red-200">Exceeds Remaining Cap</span>
                    <span>
                      Entered <strong>${investInputVal.toLocaleString()} USDC</strong>, but this pool only requires{' '}
                      <strong>${remainingToFund.toLocaleString()} USDC</strong> to reach its goal.
                    </span>
                    <button
                      type="button"
                      onClick={() => {
                        setInvestAmount(remainingToFund.toString());
                        setActionError(null);
                      }}
                      className="mt-1 text-xs text-brand-400 hover:text-brand-300 font-semibold underline block"
                    >
                      Set to exact remaining (${remainingToFund.toLocaleString()} USDC)
                    </button>
                  </div>
                </div>
              )}
            </div>

            {/* Live Projected Return Preview */}
            {investInputVal > 0 && (
              <div className="p-3.5 rounded-lg bg-slate-800/60 border border-slate-700/60 space-y-2 text-xs">
                <div className="flex items-center justify-between text-slate-400">
                  <span className="flex items-center space-x-1.5">
                    <Target className="w-3.5 h-3.5 text-brand-400" />
                    <span>Contract Cap Multiple:</span>
                  </span>
                  <span className="font-mono text-white font-semibold">{capMultiple.toFixed(2)}x</span>
                </div>
                <div className="flex items-center justify-between text-slate-400">
                  <span>Target Return Payout:</span>
                  <span className="font-mono text-emerald-400 font-bold">
                    ${investTargetReturn.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC
                  </span>
                </div>
                <div className="flex items-center justify-between text-slate-400">
                  <span>Projected Net Profit:</span>
                  <span className="font-mono text-emerald-400 font-semibold">
                    +${investNetProfit.toLocaleString(undefined, { minimumFractionDigits: 2, maximumFractionDigits: 2 })} USDC (+{netRoiPercent.toFixed(0)}% ROI)
                  </span>
                </div>
              </div>
            )}

            {/* Error Message Box */}
            {displayError && (
              <div className="p-3.5 rounded-lg bg-red-950/60 border border-red-500/50 text-xs text-red-200 flex items-start space-x-2.5">
                <AlertTriangle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
                <div className="flex-1">
                  <div className="flex items-center justify-between">
                    <strong className="block text-red-300 font-bold mb-0.5">Contribution Error</strong>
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
                  <p className="text-red-200/90 leading-relaxed mt-0.5">{displayError}</p>
                </div>
              </div>
            )}

            {stateIndex === 0 ? (
              <div className="space-y-2 pt-2">
                {needsApproval ? (
                  <button
                    onClick={handleApprove}
                    disabled={!isConnected || isPending || isConfirming}
                    className="w-full py-3 rounded-lg bg-blue-500 hover:bg-blue-600 text-white font-bold text-sm transition shadow-lg shadow-blue-500/20 active:scale-95"
                  >
                    {isConfirming ? 'Confirming Approval...' : 'Approve USDC'}
                  </button>
                ) : (
                  <button
                    onClick={handleInvest}
                    disabled={!isConnected || isPending || isConfirming || !investAmount}
                    className="w-full py-3 rounded-lg bg-brand-500 hover:bg-brand-600 text-navy-950 font-bold text-sm transition shadow-lg shadow-brand-500/20 active:scale-95"
                  >
                    {isConfirming ? 'Confirming Investment...' : 'Confirm Contribution'}
                  </button>
                )}
              </div>
            ) : (
              <div className="p-3 rounded-lg bg-slate-800/60 border border-slate-700/60 text-xs text-slate-400 text-center">
                This pool is currently in <strong className="text-brand-400">{stateStr}</strong> state. Crowdfunding is closed.
              </div>
            )}

            {isConfirming && (
              <div className="flex items-center space-x-2 text-xs text-brand-400 justify-center">
                <Clock className="w-3.5 h-3.5 animate-spin" />
                <span>Transaction confirming on Anvil...</span>
              </div>
            )}
            {isConfirmed && (
              <div className="flex items-center space-x-2 text-xs text-emerald-400 justify-center">
                <CheckCircle2 className="w-3.5 h-3.5" />
                <span>Transaction confirmed successfully!</span>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
