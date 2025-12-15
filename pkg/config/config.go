package config

import (
	"runtime"

	c "github.com/starclusterteam/go-starbox/config"
	"github.com/starclusterteam/go-starbox/errors"
)

// Go environment config
var (
	GoEnv      c.GoEnv
	GoMaxProcs int

	WebPort int

	L2Web3RPCURL string
	L2ChainID    int

	MasterWalletPrivateKey string
	MasterWalletAddress    string
)

// Setup initializes config
func Setup() error {
	GoEnv = c.FetchGoEnv()
	GoMaxProcs = c.Int("GOMAXPROCS", runtime.NumCPU())

	L2Web3RPCURL = c.String("L2_WEB3_RPC_URL", "http://localhost:8545")
	L2ChainID = c.Int("L2_CHAIN_ID", 1)

	MasterWalletAddress = c.String("MASTER_WALLET_ADDRESS", "")
	MasterWalletPrivateKey = c.String("MASTER_WALLET_PRIVATE_KEY", "")

	return validateConfig()
}

// Validate config
func validateConfig() error {
	if L2Web3RPCURL == "" {
		return ErrMissingConfig("L2_WEB3_RPC_URL")
	}
	if L2ChainID == 0 {
		return ErrMissingConfig("L2_CHAIN_ID")
	}

	if MasterWalletAddress == "" {
		return ErrMissingConfig("MASTER_WALLET_ADDRESS")
	}
	if MasterWalletPrivateKey == "" {
		return ErrMissingConfig("MASTER_WALLET_PRIVATE_KEY")
	}

	return nil
}

func ErrMissingConfig(key string) error {
	return errors.Errorf("missing config: %s", key)
}
