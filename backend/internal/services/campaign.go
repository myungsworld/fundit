package services

import (
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/myungsworld/fundit/internal/blockchain"
	"github.com/myungsworld/fundit/internal/contracts"
	"github.com/myungsworld/fundit/internal/types"
)

type CampaignService struct {
	client         *blockchain.Client
	factory        *contracts.CampaignFactory
	factoryAddress common.Address
}

func NewCampaignService(client *blockchain.Client, factoryAddr string) (*CampaignService, error) {
	if factoryAddr == "" {
		return &CampaignService{
			client: client,
		}, nil
	}

	address := common.HexToAddress(factoryAddr)
	factory, err := contracts.NewCampaignFactory(address, client.EthClient)
	if err != nil {
		return nil, err
	}

	return &CampaignService{
		client:         client,
		factory:        factory,
		factoryAddress: address,
	}, nil
}

func (s *CampaignService) GetCampaignCount() (int64, error) {
	if s.factory == nil {
		return 0, nil
	}

	count, err := s.factory.GetCampaignCount(&bind.CallOpts{})
	if err != nil {
		return 0, err
	}
	return count.Int64(), nil
}

func (s *CampaignService) GetAllCampaigns() ([]common.Address, error) {
	if s.factory == nil {
		return []common.Address{}, nil
	}

	return s.factory.GetAllCampaigns(&bind.CallOpts{})
}

func (s *CampaignService) GetCampaignsPaginated(offset, limit int64) (*types.PaginatedResponse, error) {
	if s.factory == nil {
		return &types.PaginatedResponse{
			Campaigns: []types.CampaignInfo{},
			Offset:    offset,
			Limit:     limit,
			Total:     0,
		}, nil
	}

	addresses, err := s.factory.GetCampaignsPaginated(
		&bind.CallOpts{},
		big.NewInt(offset),
		big.NewInt(limit),
	)
	if err != nil {
		return nil, err
	}

	total, err := s.GetCampaignCount()
	if err != nil {
		return nil, err
	}

	campaigns := make([]types.CampaignInfo, 0, len(addresses))
	for _, addr := range addresses {
		info, err := s.GetCampaignSummary(addr)
		if err != nil {
			continue
		}
		campaigns = append(campaigns, *info)
	}

	return &types.PaginatedResponse{
		Campaigns: campaigns,
		Offset:    offset,
		Limit:     limit,
		Total:     total,
	}, nil
}

func (s *CampaignService) GetCampaign(addr common.Address) (*types.CampaignDetail, error) {
	campaign, err := contracts.NewCampaign(addr, s.client.EthClient)
	if err != nil {
		return nil, err
	}

	summary, err := campaign.GetSummary(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	description, err := campaign.Description(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	timeLeft, err := campaign.TimeLeft(&bind.CallOpts{})
	if err != nil {
		timeLeft = big.NewInt(0)
	}

	progressPercent, err := campaign.ProgressPercent(&bind.CallOpts{})
	if err != nil {
		progressPercent = big.NewInt(0)
	}

	status := types.CampaignStatus(summary.Status)

	return &types.CampaignDetail{
		CampaignInfo: types.CampaignInfo{
			Address:          addr.Hex(),
			Creator:          summary.Creator.Hex(),
			Title:            summary.Title,
			Goal:             summary.Goal.String(),
			Deadline:         summary.Deadline.Int64(),
			TotalFunded:      summary.TotalFunded.String(),
			ContributorCount: summary.ContributorCount.Int64(),
			Status:           int(summary.Status),
			StatusText:       status.String(),
		},
		Description:     description,
		TimeLeft:        timeLeft.Int64(),
		ProgressPercent: progressPercent.Int64(),
	}, nil
}

func (s *CampaignService) GetCampaignSummary(addr common.Address) (*types.CampaignInfo, error) {
	campaign, err := contracts.NewCampaign(addr, s.client.EthClient)
	if err != nil {
		return nil, err
	}

	summary, err := campaign.GetSummary(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	status := types.CampaignStatus(summary.Status)

	return &types.CampaignInfo{
		Address:          addr.Hex(),
		Creator:          summary.Creator.Hex(),
		Title:            summary.Title,
		Goal:             summary.Goal.String(),
		Deadline:         summary.Deadline.Int64(),
		TotalFunded:      summary.TotalFunded.String(),
		ContributorCount: summary.ContributorCount.Int64(),
		Status:           int(summary.Status),
		StatusText:       status.String(),
	}, nil
}

func (s *CampaignService) GetCampaignsByCreator(creator common.Address) ([]types.CampaignInfo, error) {
	if s.factory == nil {
		return []types.CampaignInfo{}, nil
	}

	addresses, err := s.factory.GetCampaignsByCreator(&bind.CallOpts{}, creator)
	if err != nil {
		return nil, err
	}

	campaigns := make([]types.CampaignInfo, 0, len(addresses))
	for _, addr := range addresses {
		info, err := s.GetCampaignSummary(addr)
		if err != nil {
			continue
		}
		campaigns = append(campaigns, *info)
	}

	return campaigns, nil
}

func (s *CampaignService) GetFactoryInfo() (*types.FactoryInfo, error) {
	if s.factory == nil {
		return nil, nil
	}

	count, err := s.factory.GetCampaignCount(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	owner, err := s.factory.Owner(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	fee, err := s.factory.PlatformFee(&bind.CallOpts{})
	if err != nil {
		return nil, err
	}

	return &types.FactoryInfo{
		Address:       s.factoryAddress.Hex(),
		Owner:         owner.Hex(),
		CampaignCount: count.Int64(),
		PlatformFee:   fee.Int64(),
	}, nil
}
