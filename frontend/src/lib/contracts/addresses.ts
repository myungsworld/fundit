import { Address } from 'viem';

type NetworkAddresses = {
  CampaignFactory: Address;
};

type Addresses = {
  [chainId: number]: NetworkAddresses;
};

export const addresses: Addresses = {
  // Mainnet
  1: {
    CampaignFactory: '0x0000000000000000000000000000000000000000' as Address,
  },
  // Sepolia
  11155111: {
    CampaignFactory: '0x0000000000000000000000000000000000000000' as Address,
  },
  // Local (Hardhat)
  31337: {
    CampaignFactory: '0x0000000000000000000000000000000000000000' as Address,
  },
};

export const getContractAddress = (
  chainId: number,
  contract: keyof NetworkAddresses
): Address => {
  const networkAddresses = addresses[chainId];
  if (!networkAddresses) {
    throw new Error(`Unsupported chain: ${chainId}`);
  }
  return networkAddresses[contract];
};
