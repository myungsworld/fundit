'use client';

import { use, useState } from 'react';
import { useAccount } from 'wagmi';
import { Address, formatEther } from 'viem';
import { useCampaign, useFundCampaign, useRefund, useWithdraw } from '@/hooks/useContract';
import { CampaignStatus, CampaignStatusLabels } from '@/types/campaign';
import Link from 'next/link';

export default function CampaignDetailPage({
  params,
}: {
  params: Promise<{ address: string }>;
}) {
  const resolvedParams = use(params);
  const address = resolvedParams.address as Address;
  const { summary, description, timeLeft, progressPercent } = useCampaign(address);
  const { fund, isPending: isFunding, isConfirming: isConfirmingFund, isSuccess: fundSuccess } = useFundCampaign(address);
  const { refund, isPending: isRefunding, isConfirming: isConfirmingRefund } = useRefund(address);
  const { withdraw, isPending: isWithdrawing, isConfirming: isConfirmingWithdraw } = useWithdraw(address);
  const { address: userAddress, isConnected } = useAccount();
  const [amount, setAmount] = useState('');

  if (!summary) {
    return (
      <div className="max-w-4xl mx-auto">
        <div className="animate-pulse">
          <div className="h-8 bg-gray-200 rounded w-1/2 mb-4"></div>
          <div className="h-4 bg-gray-200 rounded w-full mb-2"></div>
          <div className="h-4 bg-gray-200 rounded w-3/4"></div>
        </div>
      </div>
    );
  }

  const [creator, title, goal, deadline, totalFunded, contributorCount, status] = summary as [
    Address,
    string,
    bigint,
    bigint,
    bigint,
    bigint,
    number
  ];

  const campaignStatus = status as CampaignStatus;
  const progress = Number(progressPercent || 0n);
  const remaining = Number(timeLeft || 0n);
  const daysLeft = Math.floor(remaining / 86400);
  const hoursLeft = Math.floor((remaining % 86400) / 3600);
  const isCreator = userAddress?.toLowerCase() === creator.toLowerCase();
  const canFund = campaignStatus === CampaignStatus.Active && remaining > 0;
  const canRefund = campaignStatus === CampaignStatus.Failed || (remaining <= 0 && progress < 100);
  const canWithdraw = isCreator && (campaignStatus === CampaignStatus.Successful || (remaining <= 0 && progress >= 100));

  const getStatusColor = (s: CampaignStatus) => {
    switch (s) {
      case CampaignStatus.Active:
        return 'bg-green-100 text-green-800';
      case CampaignStatus.Successful:
        return 'bg-blue-100 text-blue-800';
      case CampaignStatus.Failed:
        return 'bg-red-100 text-red-800';
      case CampaignStatus.Withdrawn:
        return 'bg-gray-100 text-gray-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  const handleFund = () => {
    if (amount && parseFloat(amount) > 0) {
      fund(amount);
    }
  };

  return (
    <div className="max-w-4xl mx-auto">
      <Link href="/campaigns" className="text-blue-600 hover:underline mb-4 inline-block">
        &larr; 캠페인 목록
      </Link>

      <div className="bg-white rounded-lg shadow-lg p-8">
        <div className="flex justify-between items-start mb-6">
          <h1 className="text-3xl font-bold text-gray-900">{title}</h1>
          <span className={`px-3 py-1 text-sm font-medium rounded-full ${getStatusColor(campaignStatus)}`}>
            {CampaignStatusLabels[campaignStatus]}
          </span>
        </div>

        <p className="text-gray-700 mb-8 whitespace-pre-wrap">{description as string}</p>

        <div className="mb-8">
          <div className="flex justify-between text-sm mb-2">
            <span className="font-medium">{formatEther(totalFunded)} ETH 모금</span>
            <span className="text-gray-600">{progress}%</span>
          </div>
          <div className="w-full bg-gray-200 rounded-full h-4">
            <div
              className="bg-blue-600 h-4 rounded-full transition-all"
              style={{ width: `${Math.min(progress, 100)}%` }}
            />
          </div>
          <div className="flex justify-between text-sm mt-2">
            <span className="text-gray-500">목표: {formatEther(goal)} ETH</span>
            <span className="text-gray-500">
              {remaining > 0 ? `${daysLeft}일 ${hoursLeft}시간 남음` : '마감됨'}
            </span>
          </div>
        </div>

        <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8 p-4 bg-gray-50 rounded-lg">
          <div>
            <p className="text-sm text-gray-500">생성자</p>
            <p className="font-medium text-sm truncate" title={creator}>
              {creator.slice(0, 8)}...{creator.slice(-6)}
            </p>
          </div>
          <div>
            <p className="text-sm text-gray-500">후원자 수</p>
            <p className="font-medium">{contributorCount.toString()}명</p>
          </div>
          <div>
            <p className="text-sm text-gray-500">마감일</p>
            <p className="font-medium">
              {new Date(Number(deadline) * 1000).toLocaleDateString('ko-KR')}
            </p>
          </div>
          <div>
            <p className="text-sm text-gray-500">컨트랙트</p>
            <p className="font-medium text-sm truncate" title={address}>
              {address.slice(0, 8)}...{address.slice(-6)}
            </p>
          </div>
        </div>

        {isConnected ? (
          <div className="border-t pt-6 space-y-4">
            {canFund && (
              <div>
                <h3 className="font-semibold mb-3">후원하기</h3>
                <div className="flex gap-3">
                  <input
                    type="number"
                    step="0.001"
                    min="0"
                    placeholder="ETH 금액"
                    value={amount}
                    onChange={(e) => setAmount(e.target.value)}
                    className="flex-1 border rounded-lg px-4 py-2 focus:ring-2 focus:ring-blue-500 focus:outline-none"
                  />
                  <button
                    onClick={handleFund}
                    disabled={isFunding || isConfirmingFund || !amount}
                    className="bg-blue-600 text-white px-6 py-2 rounded-lg hover:bg-blue-700 disabled:opacity-50"
                  >
                    {isFunding ? '서명 중...' : isConfirmingFund ? '확인 중...' : '후원하기'}
                  </button>
                </div>
                {fundSuccess && (
                  <p className="text-green-600 mt-2">후원이 완료되었습니다!</p>
                )}
              </div>
            )}

            {canRefund && (
              <div>
                <h3 className="font-semibold mb-3">환불 받기</h3>
                <p className="text-sm text-gray-600 mb-3">
                  캠페인이 목표에 도달하지 못했습니다. 후원금을 환불받을 수 있습니다.
                </p>
                <button
                  onClick={() => refund()}
                  disabled={isRefunding || isConfirmingRefund}
                  className="bg-red-600 text-white px-6 py-2 rounded-lg hover:bg-red-700 disabled:opacity-50"
                >
                  {isRefunding ? '서명 중...' : isConfirmingRefund ? '확인 중...' : '환불 받기'}
                </button>
              </div>
            )}

            {canWithdraw && (
              <div>
                <h3 className="font-semibold mb-3">출금하기</h3>
                <p className="text-sm text-gray-600 mb-3">
                  축하합니다! 캠페인이 목표를 달성했습니다. 모금액을 출금할 수 있습니다.
                </p>
                <button
                  onClick={() => withdraw()}
                  disabled={isWithdrawing || isConfirmingWithdraw}
                  className="bg-green-600 text-white px-6 py-2 rounded-lg hover:bg-green-700 disabled:opacity-50"
                >
                  {isWithdrawing ? '서명 중...' : isConfirmingWithdraw ? '확인 중...' : '출금하기'}
                </button>
              </div>
            )}

            {!canFund && !canRefund && !canWithdraw && (
              <p className="text-gray-500 text-center py-4">
                현재 이 캠페인에서 수행할 수 있는 작업이 없습니다.
              </p>
            )}
          </div>
        ) : (
          <div className="border-t pt-6 text-center">
            <p className="text-gray-600">후원하려면 지갑을 연결해주세요.</p>
          </div>
        )}
      </div>
    </div>
  );
}
