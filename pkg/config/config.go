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
// export L2_WEB3_RPC_URL="http://18.190.161.56:9650/ext/bc/C/rpc"
// export MASTER_WALLET_ADDRESS="0x8db97C7cEcE249c2b98bDC0226Cc4C2A57BF52FC"
// export MASTER_WALLET_PRIVATE_KEY="0x56289e99c94b6912bfc12adc093c9b51124f0dc54ac7a766b2bc5ccf558d8027"
// export MYSQL_DSN="root:@tcp(127.0.0.1:3306)/stress_test_db?charset=utf8mb4&parseTime=True&loc=Local"

// Setup initializes config
func Setup() error {
	GoEnv = c.FetchGoEnv()
	GoMaxProcs = c.Int("GOMAXPROCS", runtime.NumCPU())

	L2Web3RPCURL = c.String("L2_WEB3_RPC_URL", "http://127.0.0.1:9650/ext/bc/C/rpc")
	L2ChainID = c.Int("L2_CHAIN_ID", 1)

	MasterWalletAddress = c.String("MASTER_WALLET_ADDRESS", "0x8F9FcF287A196271139Fa8Ea546b3f6BEb8BF0d3")
	MasterWalletPrivateKey = c.String("MASTER_WALLET_PRIVATE_KEY", "0x56289e99c94b6912bfc12adc093c9b51124f0dc54ac7a766b2bc5ccf558d8027")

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
