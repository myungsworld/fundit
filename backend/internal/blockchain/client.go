package blockchain

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	EthClient *ethclient.Client
	ChainID   *big.Int
	rpcURL    string
}

func NewClient(rpcURL string) (*Client, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ethereum node: %w", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	return &Client{
		EthClient: client,
		ChainID:   chainID,
		rpcURL:    rpcURL,
	}, nil
}

func (c *Client) Close() {
	if c.EthClient != nil {
		c.EthClient.Close()
	}
}

func (c *Client) GetBlockNumber(ctx context.Context) (uint64, error) {
	return c.EthClient.BlockNumber(ctx)
}

func (c *Client) IsConnected(ctx context.Context) bool {
	_, err := c.EthClient.ChainID(ctx)
	return err == nil
}
