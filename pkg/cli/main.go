package cli

import (
	"github.com/ethernitychain/stress-test/pkg/config"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
)

func setDefaults(cmd *cobra.Command, _ []string) error {
	logLevel, _ := cmd.Flags().GetString("log-level")
	if logLevel != "" {
		level, err := logrus.ParseLevel(logLevel)
		if err != nil {
			logrus.Fatalf("Failed to parse level from LOG_SEVERITY environment variable: %v", err)
		}
		logrus.SetLevel(level)
	}

	if err := config.Setup(); err != nil {
		return errors.Wrap(err, "failed to setup config")
	}

	if err := sql.Setup(); err != nil {
		return errors.Wrap(err, "failed to setup sql")
	}

	return nil
}

func NewMainCmd() *cobra.Command {
	mainCmd := &cobra.Command{
		Use:               "stress-test",
		Short:             "CLI to stress test ERN chain",
		Long:              "CLI to stress test ERN chain",
		PersistentPreRunE: setDefaults,
	}

	mainCmd.PersistentFlags().String("log-level", "", "log level")

	mainCmd.AddCommand(NewInitDBCmd())
	mainCmd.AddCommand(NewGenerateCmd())
	mainCmd.AddCommand(NewFundETHCmd())
	mainCmd.AddCommand(NewLatestBlockCmd())
	mainCmd.AddCommand(NewLoopCmd())
	mainCmd.AddCommand(NewGenerateTxsCmd())
	mainCmd.AddCommand(NewExportTxsCmd())

	return mainCmd
}
