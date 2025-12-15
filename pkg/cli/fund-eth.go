package cli

import (
	"context"
	"math/big"

	"github.com/ethernitychain/stress-test/pkg/funding"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
)

func fundETHRun(cmd *cobra.Command, _ []string) error {
	amountStr, err := cmd.Flags().GetString("amount")
	if err != nil {
		return errors.Wrap(err, "failed to get amount")
	}
	amount, ok := big.NewInt(0).SetString(amountStr, 10)
	if !ok {
		return errors.Wrap(err, "failed to parse amount")
	}

	count, err := cmd.Flags().GetInt("count")
	if err != nil {
		return errors.Wrap(err, "failed to get count")
	}

	ctx := context.Background()

	if err := funding.FundETH(ctx, count, amount); err != nil {
		return errors.Wrap(err, "failed to fund eth")
	}

	return nil
}

func NewFundETHCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "fund-eth",
		Short: "Fund ETH to all addresses",
		Long:  "Fund ETH to all addresses",
		RunE:  fundETHRun,
	}

	cmd.Flags().StringP("amount", "a", "50000000000000000", "amount to fund (default 0.05ETH)")
	cmd.Flags().IntP("count", "c", 1, "number of addresses to fund")

	return cmd
}
