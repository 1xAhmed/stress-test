package eth

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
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
	TransferFromNativeWithNonce(ctx context.Context, to *sql.Wallet, amount *big.Int, nonce uint64) (string, error)
	GetTransactionReceipt(ctx context.Context, txHash string) (*types.Receipt, error)
	GenerateSignedETHTransfer(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int) (string, *types.Transaction, error)
	SendRawTransaction(ctx context.Context, txHex string) error
	PendingNonce(ctx context.Context, address string) (uint64, error)
	GenerateSignedETHTransferWithNonce(ctx context.Context, from *sql.Wallet, to *sql.Wallet, amount *big.Int, nonce uint64) (string, *types.Transaction, error)
}

func NewETHClient() (EthereumClient, error) {
	return NewWeb3Client(config.L2Web3RPCURL, config.L2ChainID)
}
