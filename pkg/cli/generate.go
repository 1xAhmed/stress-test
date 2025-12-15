package cli

import (
	"context"

	"github.com/ethernitychain/stress-test/pkg/eth"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/log"
)

func generateRun(cmd *cobra.Command, args []string) {
	count, _ := cmd.Flags().GetInt("count")

	if count == 0 {
		return
	}

	db := sql.NewRepository()
	ctx := context.Background()

	for i := 0; i < count; i++ {
		// generate wallet
		wallet, err := eth.GenerateWalletWithSeed()
		if err != nil {
			log.PanicExit(err)
		}

		w := &sql.Wallet{
			Address:    wallet.Address,
			PrivateKey: wallet.PrivateKey,
		}

		if err := db.InsertWallet(ctx, w); err != nil {
			log.Errorf("failed to create wallet: %v", err)
			return
		}
	}
}

func NewGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate wallets",
		Run:   generateRun,
	}

	cmd.Flags().IntP("count", "c", 0, "Number of wallets to generate")

	return cmd
}
