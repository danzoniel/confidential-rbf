import { http, createConfig } from 'wagmi';
import { defineChain } from 'viem';
import { bscTestnet } from 'wagmi/chains';
import { injected } from 'wagmi/connectors';

export const IS_ANVIL_MODE = import.meta.env.VITE_CHAIN_ID === '31337';

export const BSC_TESTNET_RPC_URL =
  import.meta.env.VITE_BSC_TESTNET_RPC_URL ||
  'https://data-seed-prebsc-1-s1.binance.org:8545';

export const ANVIL_RPC_URL =
  import.meta.env.VITE_ANVIL_RPC_URL || 'http://127.0.0.1:8545';

export const anvilLocal = defineChain({
  id: 31337,
  name: 'Anvil Localhost',
  nativeCurrency: {
    decimals: 18,
    name: 'Ether',
    symbol: 'ETH',
  },
  rpcUrls: {
    default: { http: [ANVIL_RPC_URL] },
  },
});

export const wagmiConfig = createConfig({
  chains: IS_ANVIL_MODE ? [anvilLocal, bscTestnet] : [bscTestnet, anvilLocal],
  connectors: [injected()],
  transports: {
    [anvilLocal.id]: http(ANVIL_RPC_URL),
    [bscTestnet.id]: http(BSC_TESTNET_RPC_URL),
  },
});
