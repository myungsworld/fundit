'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useAccount } from 'wagmi';
import { useCreateCampaign } from '@/hooks/useContract';
import Link from 'next/link';

export default function CreateCampaignPage() {
  const router = useRouter();
  const { isConnected } = useAccount();
  const { createCampaign, isPending, isConfirming, isSuccess, error } = useCreateCampaign();

  const [form, setForm] = useState({
    title: '',
    description: '',
    goal: '',
    duration: '30',
  });

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!form.title || !form.description || !form.goal) {
      return;
    }

    await createCampaign(
      form.title,
      form.description,
      form.goal,
      parseInt(form.duration)
    );
  };

  if (!isConnected) {
    return (
      <div className="max-w-2xl mx-auto text-center py-16">
        <div className="w-16 h-16 bg-gray-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg className="w-8 h-8 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
          </svg>
        </div>
        <h2 className="text-xl font-semibold mb-2">지갑 연결 필요</h2>
        <p className="text-gray-600 mb-4">캠페인을 생성하려면 지갑을 연결해주세요.</p>
        <Link href="/" className="text-blue-600 hover:underline">
          홈으로 돌아가기
        </Link>
      </div>
    );
  }

  if (isSuccess) {
    return (
      <div className="max-w-2xl mx-auto text-center py-16">
        <div className="w-16 h-16 bg-green-100 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg className="w-8 h-8 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
          </svg>
        </div>
        <h2 className="text-2xl font-bold text-green-600 mb-4">캠페인이 생성되었습니다!</h2>
        <p className="text-gray-600 mb-6">
          블록체인에 캠페인이 성공적으로 등록되었습니다.
        </p>
        <button
          onClick={() => router.push('/campaigns')}
          className="px-6 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700"
        >
          캠페인 목록 보기
        </button>
      </div>
    );
  }

  return (
    <div className="max-w-2xl mx-auto">
      <Link href="/campaigns" className="text-blue-600 hover:underline mb-4 inline-block">
        &larr; 캠페인 목록
      </Link>

      <div className="bg-white rounded-lg shadow-lg p-8">
        <h1 className="text-3xl font-bold mb-2">새 캠페인 만들기</h1>
        <p className="text-gray-600 mb-8">
          블록체인에 기록되는 투명한 크라우드펀딩 캠페인을 시작하세요.
        </p>

        <form onSubmit={handleSubmit} className="space-y-6">
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              캠페인 제목 *
            </label>
            <input
              type="text"
              required
              maxLength={100}
              value={form.title}
              onChange={(e) => setForm({ ...form, title: e.target.value })}
              className="w-full border rounded-lg px-4 py-3 focus:ring-2 focus:ring-blue-500 focus:outline-none"
              placeholder="캠페인 제목을 입력하세요"
            />
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-700 mb-2">
              설명 *
            </label>
            <textarea
              required
              rows={5}
              maxLength={1000}
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
              className="w-full border rounded-lg px-4 py-3 focus:ring-2 focus:ring-blue-500 focus:outline-none resize-none"
              placeholder="캠페인에 대해 상세히 설명해주세요. 목적, 계획, 사용 용도 등을 포함하면 좋습니다."
            />
            <p className="text-sm text-gray-500 mt-1">
              {form.description.length}/1000
            </p>
          </div>

          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                목표 금액 (ETH) *
              </label>
              <input
                type="number"
                step="0.001"
                min="0.001"
                required
                value={form.goal}
                onChange={(e) => setForm({ ...form, goal: e.target.value })}
                className="w-full border rounded-lg px-4 py-3 focus:ring-2 focus:ring-blue-500 focus:outline-none"
                placeholder="1.0"
              />
            </div>

            <div>
              <label className="block text-sm font-medium text-gray-700 mb-2">
                기간 (일)
              </label>
              <select
                value={form.duration}
                onChange={(e) => setForm({ ...form, duration: e.target.value })}
                className="w-full border rounded-lg px-4 py-3 focus:ring-2 focus:ring-blue-500 focus:outline-none bg-white"
              >
                <option value="7">7일</option>
                <option value="14">14일</option>
                <option value="30">30일</option>
                <option value="60">60일</option>
                <option value="90">90일</option>
              </select>
            </div>
          </div>

          {error && (
            <div className="p-4 bg-red-50 border border-red-200 rounded-lg">
              <p className="text-red-600 text-sm">{error.message}</p>
            </div>
          )}

          <div className="bg-gray-50 p-4 rounded-lg">
            <h3 className="font-medium mb-2">참고 사항</h3>
            <ul className="text-sm text-gray-600 space-y-1">
              <li>• 캠페인 생성 시 가스비가 발생합니다.</li>
              <li>• 목표 달성 시에만 모금액을 출금할 수 있습니다.</li>
              <li>• 목표 미달 시 후원자들은 자동으로 환불받을 수 있습니다.</li>
              <li>• 한번 생성된 캠페인은 수정하거나 삭제할 수 없습니다.</li>
            </ul>
          </div>

          <button
            type="submit"
            disabled={isPending || isConfirming}
            className="w-full py-3 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:opacity-50 font-medium"
          >
            {isPending ? '트랜잭션 서명 중...' : isConfirming ? '블록체인 확인 중...' : '캠페인 생성'}
          </button>
        </form>
      </div>
    </div>
  );
}
