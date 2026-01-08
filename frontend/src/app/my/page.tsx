'use client';

import { useAccount, useChainId } from 'wagmi';
import { useReadContract } from 'wagmi';
import { Address } from 'viem';
import { CampaignCard } from '@/components/campaign/CampaignCard';
import { getContractAddress } from '@/lib/contracts/addresses';
import CampaignFactoryABI from '@/lib/contracts/abi/CampaignFactory.json';
import Link from 'next/link';

export default function MyPage() {
  const { address, isConnected } = useAccount();
  const chainId = useChainId();

  let factoryAddress: Address;
  try {
    factoryAddress = getContractAddress(chainId, 'CampaignFactory');
  } catch {
    factoryAddress = '0x0000000000000000000000000000000000000000';
  }

  const { data: myCampaigns } = useReadContract({
    address: factoryAddress,
    abi: CampaignFactoryABI,
    functionName: 'getCampaignsByCreator',
    args: address ? [address] : undefined,
  });

  if (!isConnected) {
    return (
      <div className="max-w-4xl mx-auto text-center py-16">
        <div className="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg className="w-8 h-8 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
          </svg>
        </div>
        <h2 className="text-xl font-semibold mb-2">지갑 연결 필요</h2>
        <p className="text-gray-600 mb-4">내 활동을 보려면 지갑을 연결해주세요.</p>
        <Link href="/" className="text-blue-600 hover:underline">
          홈으로 돌아가기
        </Link>
      </div>
    );
  }

  const campaigns = myCampaigns as Address[] | undefined;

  return (
    <div className="max-w-4xl mx-auto">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-gray-900 mb-2">내 활동</h1>
        <p className="text-gray-600">
          연결된 지갑: {address?.slice(0, 8)}...{address?.slice(-6)}
        </p>
      </div>

      <section className="mb-12">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-xl font-semibold">내가 만든 캠페인</h2>
          <Link
            href="/campaigns/create"
            className="text-blue-600 hover:underline text-sm"
          >
            새 캠페인 만들기 &rarr;
          </Link>
        </div>

        {campaigns && campaigns.length > 0 ? (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            {campaigns.map((campaignAddress) => (
              <CampaignCard key={campaignAddress} address={campaignAddress} />
            ))}
          </div>
        ) : (
          <div className="text-center py-12 bg-white rounded-lg shadow">
            <p className="text-gray-500 mb-4">아직 만든 캠페인이 없습니다.</p>
            <Link
              href="/campaigns/create"
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
            >
              첫 캠페인 만들기
            </Link>
          </div>
        )}
      </section>
    </div>
  );
}
