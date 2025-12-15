package cli

import (
	"context"

	"github.com/ethernitychain/stress-test/pkg/eth"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
	"github.com/starclusterteam/go-starbox/log"
)

func latestBlockRun(cmd *cobra.Command, args []string) error {
	web3, err := eth.NewETHClient()
	if err != nil {
		log.PanicExit(errors.Wrap(err, "failed to create web3 client"))
	}

	block, err := web3.GetLatestBlock(context.Background())
	if err != nil {
		log.PanicExit(errors.Wrap(err, "failed to get latest block"))
	}

	log.Infof("Latest block: %d", block.Int64())

	return nil
}

func NewLatestBlockCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "latest-block",
		Short: "Print the latest block",
		RunE:  latestBlockRun,
	}

	return cmd
}
