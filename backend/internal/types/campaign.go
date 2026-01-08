package types

type CampaignStatus int

const (
	StatusActive CampaignStatus = iota
	StatusSuccessful
	StatusFailed
	StatusWithdrawn
)

func (s CampaignStatus) String() string {
	switch s {
	case StatusActive:
		return "Active"
	case StatusSuccessful:
		return "Successful"
	case StatusFailed:
		return "Failed"
	case StatusWithdrawn:
		return "Withdrawn"
	default:
		return "Unknown"
	}
}

type CampaignInfo struct {
	Address          string `json:"address"`
	Creator          string `json:"creator"`
	Title            string `json:"title"`
	Goal             string `json:"goal"`
	Deadline         int64  `json:"deadline"`
	TotalFunded      string `json:"totalFunded"`
	ContributorCount int64  `json:"contributorCount"`
	Status           int    `json:"status"`
	StatusText       string `json:"statusText"`
}

type CampaignDetail struct {
	CampaignInfo
	Description     string `json:"description"`
	TimeLeft        int64  `json:"timeLeft"`
	ProgressPercent int64  `json:"progressPercent"`
}

type FactoryInfo struct {
	Address       string `json:"address"`
	Owner         string `json:"owner"`
	CampaignCount int64  `json:"campaignCount"`
	PlatformFee   int64  `json:"platformFee"`
}

type PaginatedResponse struct {
	Campaigns []CampaignInfo `json:"campaigns"`
	Offset    int64          `json:"offset"`
	Limit     int64          `json:"limit"`
	Total     int64          `json:"total"`
}
