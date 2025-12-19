package ethereum

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Client struct {
	rpc      *ethclient.Client
	contract common.Address
}

func NewClient(rpcURL string, contractAddress string) (*Client, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum node: %w", err)
	}

	return &Client{
		rpc:      client,
		contract: common.HexToAddress(contractAddress),
	}, nil
}

func (c *Client) GetSharePrice(ctx context.Context, blockNumber int64) (*big.Int, error) {
	// convertToAssets(uint256) function signature: 0x07a2d13a
	data := common.FromHex("0x07a2d13a")

	// 1 share = 1e18 (18 decimals) -
	// TODO: should probably be fetched dynamically
	oneShare := new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	sharesPadded := common.LeftPadBytes(oneShare.Bytes(), 32)
	data = append(data, sharesPadded...)

	msg := ethereum.CallMsg{
		To:   &c.contract,
		Data: data,
	}

	block := big.NewInt(blockNumber)
	result, err := c.rpc.CallContract(ctx, msg, block)
	if err != nil {
		return nil, fmt.Errorf("failed to call convertToAssets: %w", err)
	}

	assets := new(big.Int).SetBytes(result)
	if assets.Sign() < 0 {
		return nil, fmt.Errorf("convertToAssets returned negative value")
	}

	return assets, nil
}
