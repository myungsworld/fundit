'use client';

import Link from 'next/link';
import { useCampaignFactory } from '@/hooks/useContract';
import { CampaignCard } from '@/components/campaign/CampaignCard';
import { Address } from 'viem';

export default function CampaignsPage() {
  const { allCampaigns, campaignCount } = useCampaignFactory();

  return (
    <div>
      <div className="flex justify-between items-center mb-8">
        <div>
          <h1 className="text-3xl font-bold text-gray-900">캠페인 목록</h1>
          <p className="text-gray-600 mt-1">
            총 {campaignCount?.toString() || 0}개의 캠페인
          </p>
        </div>
        <Link
          href="/campaigns/create"
          className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          캠페인 만들기
        </Link>
      </div>

      {allCampaigns && (allCampaigns as Address[]).length > 0 ? (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {(allCampaigns as Address[]).map((address) => (
            <CampaignCard key={address} address={address} />
          ))}
        </div>
      ) : (
        <div className="text-center py-16 bg-white rounded-lg shadow">
          <div className="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg className="w-8 h-8 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M20 13V6a2 2 0 00-2-2H6a2 2 0 00-2 2v7m16 0v5a2 2 0 01-2 2H6a2 2 0 01-2-2v-5m16 0h-2.586a1 1 0 00-.707.293l-2.414 2.414a1 1 0 01-.707.293h-3.172a1 1 0 01-.707-.293l-2.414-2.414A1 1 0 006.586 13H4" />
            </svg>
          </div>
          <h3 className="text-lg font-medium text-gray-900 mb-2">아직 캠페인이 없습니다</h3>
          <p className="text-gray-500 mb-6">첫 번째 캠페인을 만들어보세요!</p>
          <Link
            href="/campaigns/create"
            className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
          >
            캠페인 만들기
          </Link>
        </div>
      )}
    </div>
  );
}
