import React from 'react';
import { useAccount, useConnect, useDisconnect, useBalance, useWriteContract } from 'wagmi';
import { parseUnits } from 'viem';
import { Wallet, LogOut, Coins, ShieldCheck, Sparkles } from 'lucide-react';
import { CONTRACT_ADDRESSES, ERC20_ABI } from '../config/contracts';

interface NavbarProps {
  currentTab: 'investor' | 'startup' | 'admin';
  setTab: (tab: 'investor' | 'startup' | 'admin') => void;
}

export const Navbar: React.FC<NavbarProps> = ({ currentTab, setTab }) => {
  const { address, isConnected } = useAccount();
  const { connect, connectors } = useConnect();
  const { disconnect } = useDisconnect();
  const { data: usdcBalance, refetch: refetchUsdc } = useBalance({
    address,
    token: CONTRACT_ADDRESSES.USDC,
  });

  const { data: ethBalance, refetch: refetchEth } = useBalance({
    address,
  });

  const [isMinting, setIsMinting] = React.useState(false);

  const handleFaucet = async () => {
    if (!address) return;
    setIsMinting(true);
    try {
      // 1. Give the connected wallet 10 ETH for gas via Anvil cheatcode
      await fetch('http://127.0.0.1:8545', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          jsonrpc: '2.0',
          id: 1,
          method: 'anvil_setBalance',
          params: [address, '0x8ac7230489e80000'], // 10 ETH in wei (10 * 1e18)
        }),
      });

      // 2. Mint 10,000 USDC gaslessly via deployer/node call
      // Call mint(to, 10_000 * 1e6) on MockUSDC:
      // Function selector: 0x40c10f19
      // address padded to 32 bytes + amount (10000 * 1e6 = 10000000000 = 0x2540be400)
      const cleanAddr = address.toLowerCase().replace('0x', '').padStart(64, '0');
      const amountHex = BigInt(10000 * 1e6).toString(16).padStart(64, '0');
      const calldata = `0x40c10f19${cleanAddr}${amountHex}`;

      await fetch('http://127.0.0.1:8545', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          jsonrpc: '2.0',
          id: 2,
          method: 'eth_sendTransaction',
          params: [
            {
              from: '0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266', // Anvil account #0
              to: CONTRACT_ADDRESSES.USDC,
              data: calldata,
            },
          ],
        }),
      });

      // 3. Transfer 10,000 Demo Pool shares (dSTART) so the wallet can immediately earn royalties
      const transferCalldata = `0xa9059cbb${cleanAddr}${amountHex}`;
      await fetch('http://127.0.0.1:8545', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          jsonrpc: '2.0',
          id: 3,
          method: 'eth_sendTransaction',
          params: [
            {
              from: '0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266', // Anvil account #0
              to: CONTRACT_ADDRESSES.DEMO_POOL,
              data: transferCalldata,
            },
          ],
        }),
      });

      setTimeout(() => {
        refetchEth();
        refetchUsdc();
      }, 500);
    } catch (err) {
      console.error('Faucet error:', err);
    } finally {
      setIsMinting(false);
    }
  };

  return (
    <header className="border-b border-slate-800 bg-navy-900/80 backdrop-blur sticky top-0 z-50">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-16 flex items-center justify-between">
        <div className="flex items-center space-x-6">
          <div className="flex items-center space-x-2">
            <div className="w-9 h-9 rounded-lg bg-gradient-to-tr from-brand-600 to-emerald-400 flex items-center justify-center shadow-lg shadow-brand-500/20">
              <ShieldCheck className="w-5 h-5 text-navy-950 font-bold" />
            </div>
            <div>
              <span className="font-bold text-lg tracking-tight bg-gradient-to-r from-white via-slate-200 to-brand-400 bg-clip-text text-transparent">
                AccelerateRBF
              </span>
              <span className="ml-2 text-xs font-mono px-2 py-0.5 rounded bg-brand-900/60 text-brand-400 border border-brand-500/30">
                Anvil 31337
              </span>
            </div>
          </div>

          <nav className="hidden md:flex space-x-1">
            <button
              onClick={() => setTab('investor')}
              className={`px-3 py-1.5 rounded-md text-sm font-medium transition-colors ${
                currentTab === 'investor'
                  ? 'bg-slate-800 text-brand-400 shadow-sm'
                  : 'text-slate-400 hover:text-white hover:bg-slate-800/50'
              }`}
            >
              Investor Portal
            </button>
            <button
              onClick={() => setTab('startup')}
              className={`px-3 py-1.5 rounded-md text-sm font-medium transition-colors ${
                currentTab === 'startup'
                  ? 'bg-slate-800 text-brand-400 shadow-sm'
                  : 'text-slate-400 hover:text-white hover:bg-slate-800/50'
              }`}
            >
              Startup Portal
            </button>
            <button
              onClick={() => setTab('admin')}
              className={`px-3 py-1.5 rounded-md text-sm font-medium transition-colors ${
                currentTab === 'admin'
                  ? 'bg-slate-800 text-brand-400 shadow-sm'
                  : 'text-slate-400 hover:text-white hover:bg-slate-800/50'
              }`}
            >
              Safety Reserve
            </button>
          </nav>
        </div>

        <div className="flex items-center space-x-3">
          {isConnected && (
            <>
              <button
                onClick={handleFaucet}
                disabled={isMinting}
                className="hidden sm:inline-flex items-center space-x-1 px-2.5 py-1 rounded-full bg-brand-500/10 hover:bg-brand-500/20 border border-brand-500/30 text-xs text-brand-400 font-medium transition active:scale-95 disabled:opacity-50"
                title="Mint 10,000 test USDC to your connected wallet"
              >
                <Sparkles className="w-3.5 h-3.5" />
                <span>{isMinting ? 'Minting...' : 'Faucet (+10k)'}</span>
              </button>

              {usdcBalance && (
                <div className="hidden sm:flex items-center space-x-1.5 px-3 py-1 rounded-full bg-slate-800/80 border border-slate-700/60 text-xs text-slate-300 font-mono">
                  <Coins className="w-3.5 h-3.5 text-brand-400" />
                  <span>{Number(usdcBalance.formatted).toLocaleString(undefined, { maximumFractionDigits: 2 })} USDC</span>
                </div>
              )}
            </>
          )}

          {isConnected ? (
            <div className="flex items-center space-x-2">
              <div className="px-3 py-1.5 rounded-lg bg-slate-800 border border-slate-700 text-xs font-mono text-slate-300">
                {address?.slice(0, 6)}...{address?.slice(-4)}
              </div>
              <button
                onClick={() => disconnect()}
                className="p-1.5 rounded-lg hover:bg-slate-800 text-slate-400 hover:text-red-400 transition"
                title="Disconnect"
              >
                <LogOut className="w-4 h-4" />
              </button>
            </div>
          ) : (
            <button
              onClick={() => connect({ connector: connectors[0] })}
              className="inline-flex items-center space-x-2 px-4 py-2 rounded-lg bg-brand-500 hover:bg-brand-600 text-navy-950 font-semibold text-sm transition shadow-lg shadow-brand-500/20 active:scale-95"
            >
              <Wallet className="w-4 h-4" />
              <span>Connect Wallet</span>
            </button>
          )}
        </div>
      </div>
    </header>
  );
};

