export enum CampaignStatus {
  Active = 0,
  Successful = 1,
  Failed = 2,
  Withdrawn = 3,
}

export const CampaignStatusLabels: Record<CampaignStatus, string> = {
  [CampaignStatus.Active]: '진행 중',
  [CampaignStatus.Successful]: '목표 달성',
  [CampaignStatus.Failed]: '실패',
  [CampaignStatus.Withdrawn]: '출금 완료',
};

export interface CampaignSummary {
  creator: `0x${string}`;
  title: string;
  goal: bigint;
  deadline: bigint;
  totalFunded: bigint;
  contributorCount: bigint;
  status: number;
}

export interface CampaignInfo {
  address: string;
  creator: string;
  title: string;
  goal: string;
  deadline: number;
  totalFunded: string;
  contributorCount: number;
  status: number;
  statusText: string;
}

export interface CampaignDetail extends CampaignInfo {
  description: string;
  timeLeft: number;
  progressPercent: number;
}
