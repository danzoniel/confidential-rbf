package chain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/your-org/rbf-engine/pkg/contracts"
)

type EngineChainClient struct {
	Client     *ethclient.Client
	PrivateKey *ecdsa.PrivateKey
	ChainID    *big.Int
	From       common.Address
}

func NewEngineChainClient(rpcURL string, hexPrivateKey string) (*EngineChainClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to dial RPC: %w", err)
	}

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to fetch chainID: %w", err)
	}

	pk, err := crypto.HexToECDSA(hexPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	fromAddress := crypto.PubkeyToAddress(pk.PublicKey)

	return &EngineChainClient{
		Client:     client,
		PrivateKey: pk,
		ChainID:    chainID,
		From:       fromAddress,
	}, nil
}

// GetTransactor builds an authorized bind.TransactOpts with updated nonce and gas fees
func (c *EngineChainClient) GetTransactor(ctx context.Context) (*bind.TransactOpts, error) {
	auth, err := bind.NewKeyedTransactorWithChainID(c.PrivateKey, c.ChainID)
	if err != nil {
		return nil, err
	}

	auth.Context = ctx
	return auth, nil
}

// Pool returns an instance of the auto-generated RBFPool contract binding
func (c *EngineChainClient) Pool(poolAddress common.Address) (*contracts.RBFPool, error) {
	return contracts.NewRBFPool(poolAddress, c.Client)
}
