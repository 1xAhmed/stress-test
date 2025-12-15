package cli

import (
	"context"

	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/log"
)

func initDBRun(cmd *cobra.Command, args []string) {
	db := sql.NewRepository()
	ctx := context.Background()

	if err := db.Init(ctx); err != nil {
		log.PanicExit(err)
	}
}

func NewInitDBCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "init-db",
		Short: "Initialize database",
		Run:   initDBRun,
	}

	return cmd
}
