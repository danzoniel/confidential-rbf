import { http, createConfig } from 'wagmi';
import { defineChain } from 'viem';
import { injected } from 'wagmi/connectors';

export const anvilLocal = defineChain({
  id: 31337,
  name: 'Anvil Localhost',
  nativeCurrency: {
    decimals: 18,
    name: 'Ether',
    symbol: 'ETH',
  },
  rpcUrls: {
    default: { http: ['http://127.0.0.1:8545'] },
  },
});

export const wagmiConfig = createConfig({
  chains: [anvilLocal],
  connectors: [
    injected(),
  ],
  transports: {
    [anvilLocal.id]: http('http://127.0.0.1:8545'),
  },
});

