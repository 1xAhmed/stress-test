package cli

import (
	"github.com/ethernitychain/stress-test/pkg/loop"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
	"github.com/starclusterteam/go-starbox/log"
)

func loopRun(cmd *cobra.Command, args []string) error {
	concurrency, err := cmd.Flags().GetInt("concurrency")
	if err != nil {
		return errors.Wrap(err, "failed to get concurrency")
	} else if concurrency < 1 {
		return errors.New("concurrency must be greater than 0")
	}

	minAmount, err := cmd.Flags().GetFloat64("min-amount")
	if err != nil {
		return errors.Wrap(err, "failed to get min amount")
	} else if minAmount <= 0 {
		return errors.New("min amount must be greater than 0")
	}
	maxAmount, err := cmd.Flags().GetFloat64("max-amount")
	if err != nil {
		return errors.Wrap(err, "failed to get max amount")
	} else if maxAmount < minAmount {
		return errors.New("max amount must be greater than min amount")
	}

	loop, err := loop.New(concurrency, minAmount, maxAmount)
	if err != nil {
		log.PanicExit(errors.Wrap(err, "failed to create loop"))
	}

	if err := loop.Run(cmd.Context()); err != nil {
		log.PanicExit(errors.Wrap(err, "failed to run loop"))
	}

	return nil
}

func NewLoopCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "loop",
		Short: "Run transfers in loop",
		RunE:  loopRun,
	}

	cmd.PersistentFlags().IntP("concurrency", "c", 1, "concurrency")
	cmd.PersistentFlags().Float64P("min-amount", "m", 0.0001, "min amount to transfer")
	cmd.PersistentFlags().Float64P("max-amount", "M", 0.001, "max amount to transfer")

	return cmd
}
