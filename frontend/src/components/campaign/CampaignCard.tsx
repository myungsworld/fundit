'use client';

import Link from 'next/link';
import { Address, formatEther } from 'viem';
import { useCampaign } from '@/hooks/useContract';
import { CampaignStatus, CampaignStatusLabels } from '@/types/campaign';

interface CampaignCardProps {
  address: Address;
}

export function CampaignCard({ address }: CampaignCardProps) {
  const { summary, timeLeft, progressPercent } = useCampaign(address);

  if (!summary) {
    return (
      <div className="bg-white rounded-lg shadow p-6 animate-pulse">
        <div className="h-6 bg-gray-200 rounded w-3/4 mb-4"></div>
        <div className="h-4 bg-gray-200 rounded w-1/2 mb-2"></div>
        <div className="h-3 bg-gray-200 rounded-full w-full"></div>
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

  return (
    <Link href={`/campaigns/${address}`}>
      <div className="bg-white rounded-lg shadow hover:shadow-lg transition-shadow p-6 cursor-pointer">
        <div className="flex justify-between items-start mb-3">
          <h3 className="text-lg font-semibold text-gray-900 line-clamp-1">{title}</h3>
          <span className={`px-2 py-1 text-xs font-medium rounded-full ${getStatusColor(campaignStatus)}`}>
            {CampaignStatusLabels[campaignStatus]}
          </span>
        </div>

        <div className="mb-4">
          <div className="flex justify-between text-sm mb-1">
            <span className="text-gray-600">{formatEther(totalFunded)} ETH</span>
            <span className="text-gray-600">{progress}%</span>
          </div>
          <div className="w-full bg-gray-200 rounded-full h-2">
            <div
              className="bg-blue-600 h-2 rounded-full transition-all"
              style={{ width: `${Math.min(progress, 100)}%` }}
            />
          </div>
          <p className="text-right text-xs text-gray-500 mt-1">
            목표: {formatEther(goal)} ETH
          </p>
        </div>

        <div className="flex justify-between text-sm text-gray-500">
          <span>{contributorCount.toString()}명 후원</span>
          <span>
            {remaining > 0 ? `${daysLeft}일 남음` : '마감됨'}
          </span>
        </div>
      </div>
    </Link>
  );
}
