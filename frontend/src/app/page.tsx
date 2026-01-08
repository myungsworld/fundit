'use client';

import Link from 'next/link';
import { useAccount } from 'wagmi';
import { useCampaignFactory } from '@/hooks/useContract';

export default function Home() {
  const { isConnected } = useAccount();
  const { campaignCount } = useCampaignFactory();

  return (
    <div className="max-w-4xl mx-auto">
      <section className="text-center py-16">
        <h1 className="text-4xl md:text-5xl font-bold text-gray-900 mb-6">
          투명한 크라우드펀딩,<br />
          <span className="text-blue-600">Fundit</span>
        </h1>
        <p className="text-xl text-gray-600 mb-8 max-w-2xl mx-auto">
          블록체인 기반으로 모든 자금 흐름이 투명하게 기록됩니다.
          목표 달성 시 자동 출금, 실패 시 자동 환불.
        </p>
        <div className="flex justify-center gap-4">
          <Link
            href="/campaigns"
            className="px-6 py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 font-medium"
          >
            캠페인 둘러보기
          </Link>
          {isConnected && (
            <Link
              href="/campaigns/create"
              className="px-6 py-3 border border-blue-600 text-blue-600 rounded-lg hover:bg-blue-50 font-medium"
            >
              캠페인 만들기
            </Link>
          )}
        </div>
      </section>

      <section className="grid md:grid-cols-3 gap-8 py-12">
        <div className="text-center p-6">
          <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg className="w-6 h-6 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
          </div>
          <h3 className="text-lg font-semibold mb-2">투명한 자금 관리</h3>
          <p className="text-gray-600 text-sm">
            모든 후원과 출금 내역이 블록체인에 영구 기록됩니다.
          </p>
        </div>

        <div className="text-center p-6">
          <div className="w-12 h-12 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg className="w-6 h-6 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
          </div>
          <h3 className="text-lg font-semibold mb-2">스마트 컨트랙트</h3>
          <p className="text-gray-600 text-sm">
            목표 달성 시 자동 출금, 미달 시 자동 환불. 중개자 없이 안전하게.
          </p>
        </div>

        <div className="text-center p-6">
          <div className="w-12 h-12 bg-purple-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg className="w-6 h-6 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0zm6 3a2 2 0 11-4 0 2 2 0 014 0zM7 10a2 2 0 11-4 0 2 2 0 014 0z" />
            </svg>
          </div>
          <h3 className="text-lg font-semibold mb-2">글로벌 접근성</h3>
          <p className="text-gray-600 text-sm">
            지갑만 있으면 누구나 참여 가능. 국경 없는 크라우드펀딩.
          </p>
        </div>
      </section>

      {campaignCount != null && (
        <section className="text-center py-8 border-t">
          <p className="text-gray-600">
            현재 <span className="font-bold text-blue-600">{campaignCount.toString()}</span>개의 캠페인이 진행 중입니다.
          </p>
        </section>
      )}
    </div>
  );
}
