import { http, createConfig } from 'wagmi';
import { mainnet, sepolia, hardhat } from 'wagmi/chains';
import { injected, metaMask } from 'wagmi/connectors';

export const config = createConfig({
  chains: [mainnet, sepolia, hardhat],
  connectors: [
    injected(),
    metaMask(),
  ],
  transports: {
    [mainnet.id]: http(process.env.NEXT_PUBLIC_MAINNET_RPC_URL),
    [sepolia.id]: http(process.env.NEXT_PUBLIC_SEPOLIA_RPC_URL),
    [hardhat.id]: http('http://127.0.0.1:8545'),
  },
});

export const getDefaultChain = () => {
  const env = process.env.NEXT_PUBLIC_CHAIN_ENV;
  switch (env) {
    case 'mainnet':
      return mainnet;
    case 'sepolia':
      return sepolia;
    default:
      return hardhat;
  }
};

declare module 'wagmi' {
  interface Register {
    config: typeof config;
  }
}
