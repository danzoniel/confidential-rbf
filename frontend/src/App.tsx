import React, { useState, useEffect, useCallback } from 'react';
import { useReadContract, usePublicClient } from 'wagmi';
import { Navbar } from './components/Navbar';
import { InvestorView } from './components/InvestorView';
import { StartupView } from './components/StartupView';
import { AdminView } from './components/AdminView';
import {
  CONTRACT_ADDRESSES,
  ConfidentialRBFPoolFactoryABI,
  isConfiguredAddress,
} from './config/contracts';

export const App: React.FC = () => {
  const initialPools = isConfiguredAddress(CONTRACT_ADDRESSES.DEMO_POOL)
    ? [CONTRACT_ADDRESSES.DEMO_POOL]
    : [];

  const [currentTab, setTab] = useState<'investor' | 'startup' | 'admin'>('investor');
  const [selectedPool, setSelectedPool] = useState<`0x${string}`>(CONTRACT_ADDRESSES.DEMO_POOL);
  const [allPools, setAllPools] = useState<`0x${string}`[]>(initialPools);

  const client = usePublicClient();
  const factoryConfigured = isConfiguredAddress(CONTRACT_ADDRESSES.FACTORY);

  const { data: totalPools, refetch: refetchTotalPools } = useReadContract({
    address: CONTRACT_ADDRESSES.FACTORY,
    abi: ConfidentialRBFPoolFactoryABI,
    functionName: 'totalPools',
    query: { enabled: factoryConfigured },
  });

  const fetchPoolsFromFactory = useCallback(async () => {
    if (!client || !factoryConfigured) return;
    try {
      const count = await client.readContract({
        address: CONTRACT_ADDRESSES.FACTORY,
        abi: ConfidentialRBFPoolFactoryABI,
        functionName: 'totalPools',
      });

      const total = Number(count);
      const poolsList: `0x${string}`[] = isConfiguredAddress(CONTRACT_ADDRESSES.DEMO_POOL)
        ? [CONTRACT_ADDRESSES.DEMO_POOL]
        : [];

      for (let i = 0; i < total; i++) {
        const poolAddr = (await client.readContract({
          address: CONTRACT_ADDRESSES.FACTORY,
          abi: ConfidentialRBFPoolFactoryABI,
          functionName: 'allPools',
          args: [BigInt(i)],
        })) as `0x${string}`;

        if (!poolsList.includes(poolAddr)) {
          poolsList.push(poolAddr);
        }
      }
      setAllPools(poolsList);
      if (!isConfiguredAddress(selectedPool) && poolsList.length > 0) {
        setSelectedPool(poolsList[0]);
      }
    } catch (err) {
      console.error('Error fetching factory pools:', err);
    }
  }, [client, factoryConfigured, selectedPool]);

  useEffect(() => {
    fetchPoolsFromFactory();
  }, [totalPools, fetchPoolsFromFactory]);

  return (
    <div className="min-h-screen bg-navy-950 flex flex-col">
      <Navbar currentTab={currentTab} setTab={setTab} />

      <main className="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {currentTab === 'investor' && (
          <InvestorView
            selectedPool={selectedPool}
            onSelectPool={setSelectedPool}
            availablePools={allPools}
            onRefreshPools={fetchPoolsFromFactory}
          />
        )}
        {currentTab === 'startup' && (
          <StartupView
            selectedPool={selectedPool}
            onPoolCreated={() => {
              refetchTotalPools();
              fetchPoolsFromFactory();
            }}
          />
        )}
        {currentTab === 'admin' && <AdminView selectedPool={selectedPool} />}
      </main>

      <footer className="border-t border-slate-900 py-6 text-center text-xs text-slate-500">
        Confidential RBF &bull; Zama fhEVM Protocol &bull; BNB Smart Chain Testnet (Chain ID 97)
      </footer>
    </div>
  );
};

export default App;
