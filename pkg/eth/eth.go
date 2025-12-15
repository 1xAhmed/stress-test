package eth

import (
	"context"
	"math/big"

	"github.com/ethernitychain/stress-test/pkg/config"
	"github.com/ethernitychain/stress-test/pkg/sql"
)

type EthereumClient interface {
	GetLatestBlock(ctx context.Context) (*big.Int, error)
	GetNativeBalances(ctx context.Context, addresses []string) (map[string]*big.Int, error)
	GetNativeBalance(ctx context.Context, address string) (*big.Int, error)
	GetERC20Balances(ctx context.Context, tokenAddress string, addresses []string) (map[string]*big.Int, error)
	GetERC20Balance(ctx context.Context, tokenAddress string, address string) (*big.Int, error)

	TransferFromNative(ctx context.Context, to *sql.Wallet, amount *big.Int) error
	TransferETH(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int) error
	TransferERC20(ctx context.Context, token string, from *sql.Wallet, to string, amount *big.Int) error
}

func NewETHClient() (EthereumClient, error) {
	return NewWeb3Client(config.L2Web3RPCURL, config.L2ChainID)
}
