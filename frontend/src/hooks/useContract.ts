'use client';

import { useReadContract, useWriteContract, useWaitForTransactionReceipt, useChainId } from 'wagmi';
import { parseEther, Address } from 'viem';
import { getContractAddress } from '@/lib/contracts/addresses';
import CampaignFactoryABI from '@/lib/contracts/abi/CampaignFactory.json';
import CampaignABI from '@/lib/contracts/abi/Campaign.json';

// Factory 컨트랙트 훅
export function useCampaignFactory() {
  const chainId = useChainId();

  let factoryAddress: Address;
  try {
    factoryAddress = getContractAddress(chainId, 'CampaignFactory');
  } catch {
    factoryAddress = '0x0000000000000000000000000000000000000000';
  }

  const { data: campaignCount } = useReadContract({
    address: factoryAddress,
    abi: CampaignFactoryABI,
    functionName: 'getCampaignCount',
  });

  const { data: allCampaigns } = useReadContract({
    address: factoryAddress,
    abi: CampaignFactoryABI,
    functionName: 'getAllCampaigns',
  });

  return { campaignCount, allCampaigns, factoryAddress };
}

// 캠페인 목록 페이징 조회
export function useCampaignsPaginated(offset: bigint, limit: bigint) {
  const chainId = useChainId();

  let factoryAddress: Address;
  try {
    factoryAddress = getContractAddress(chainId, 'CampaignFactory');
  } catch {
    factoryAddress = '0x0000000000000000000000000000000000000000';
  }

  const { data, isLoading, error } = useReadContract({
    address: factoryAddress,
    abi: CampaignFactoryABI,
    functionName: 'getCampaignsPaginated',
    args: [offset, limit],
  });

  return { campaigns: data as Address[] | undefined, isLoading, error };
}

// 캠페인 생성 훅
export function useCreateCampaign() {
  const chainId = useChainId();

  let factoryAddress: Address;
  try {
    factoryAddress = getContractAddress(chainId, 'CampaignFactory');
  } catch {
    factoryAddress = '0x0000000000000000000000000000000000000000';
  }

  const { writeContract, data: hash, isPending, error } = useWriteContract();
  const { isLoading: isConfirming, isSuccess } = useWaitForTransactionReceipt({ hash });

  const createCampaign = async (
    title: string,
    description: string,
    goalEth: string,
    durationDays: number
  ) => {
    writeContract({
      address: factoryAddress,
      abi: CampaignFactoryABI,
      functionName: 'createCampaign',
      args: [title, description, parseEther(goalEth), BigInt(durationDays)],
    });
  };

  return { createCampaign, hash, isPending, isConfirming, isSuccess, error };
}

// 개별 캠페인 훅
export function useCampaign(address: Address) {
  const { data: summary } = useReadContract({
    address,
    abi: CampaignABI,
    functionName: 'getSummary',
  });

  const { data: description } = useReadContract({
    address,
    abi: CampaignABI,
    functionName: 'description',
  });

  const { data: timeLeft } = useReadContract({
    address,
    abi: CampaignABI,
    functionName: 'timeLeft',
  });

  const { data: progressPercent } = useReadContract({
    address,
    abi: CampaignABI,
    functionName: 'progressPercent',
  });

  return { summary, description, timeLeft, progressPercent };
}

// 후원하기 훅
export function useFundCampaign(address: Address) {
  const { writeContract, data: hash, isPending, error } = useWriteContract();
  const { isLoading: isConfirming, isSuccess } = useWaitForTransactionReceipt({ hash });

  const fund = async (amountEth: string) => {
    writeContract({
      address,
      abi: CampaignABI,
      functionName: 'fund',
      value: parseEther(amountEth),
    });
  };

  return { fund, hash, isPending, isConfirming, isSuccess, error };
}

// 환불 훅
export function useRefund(address: Address) {
  const { writeContract, data: hash, isPending, error } = useWriteContract();
  const { isLoading: isConfirming, isSuccess } = useWaitForTransactionReceipt({ hash });

  const refund = async () => {
    writeContract({
      address,
      abi: CampaignABI,
      functionName: 'refund',
    });
  };

  return { refund, hash, isPending, isConfirming, isSuccess, error };
}

// 출금 훅 (창작자용)
export function useWithdraw(address: Address) {
  const { writeContract, data: hash, isPending, error } = useWriteContract();
  const { isLoading: isConfirming, isSuccess } = useWaitForTransactionReceipt({ hash });

  const withdraw = async () => {
    writeContract({
      address,
      abi: CampaignABI,
      functionName: 'withdraw',
    });
  };

  return { withdraw, hash, isPending, isConfirming, isSuccess, error };
}
