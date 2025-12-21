package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"os"

	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
	"github.com/starclusterteam/go-starbox/log"
)

type ExportedTx struct {
	Hash       string `json:"hash"`
	SignedData string `json:"data"`
	Nonce      uint64 `json:"nonce"`
	From       string `json:"from"`
	To         string `json:"to"`
	GasPrice   string `json:"gas_price"`
	GasLimit   uint64 `json:"gas_limit"`
	Value      string `json:"value"`
}

func exportTxsRun(cmd *cobra.Command, _ []string) error {
	outputFile, err := cmd.Flags().GetString("output")
	if err != nil {
		return errors.Wrap(err, "failed to get output file")
	}

	batchSize, err := cmd.Flags().GetInt("batch-size")
	if err != nil {
		return errors.Wrap(err, "failed to get batch size")
	}

	status, err := cmd.Flags().GetString("status")
	if err != nil {
		return errors.Wrap(err, "failed to get status")
	}

	_ = context.Background()
	repo := sql.NewRepository()

	file, err := os.Create(outputFile)
	if err != nil {
		return errors.Wrapf(err, "failed to create output file %s", outputFile)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	totalExported := 0
	offset := 0

	for {
		// Fix: Pass offset to the query
		var txs []sql.SignedTransaction
		err := repo.(*sql.Repository).DB().
			Where("status = ?", status).
			Limit(batchSize).
			Offset(offset).
			Find(&txs).Error

		if err != nil {
			return errors.Wrap(err, "failed to fetch txs")
		}

		if len(txs) == 0 {
			break
		}

		for _, tx := range txs {
			exported := &ExportedTx{
				Hash:       tx.Hash,
				SignedData: tx.SignedTxData,
				Nonce:      tx.Nonce,
				From:       tx.FromAddress,
				To:         tx.ToAddress,
				GasPrice:   tx.GasPrice,
				GasLimit:   tx.GasLimit,
				Value:      tx.Value,
			}

			jsonBytes, err := json.Marshal(exported)
			if err != nil {
				return errors.Wrapf(err, "failed to marshal tx %s", tx.Hash)
			}

			if _, err := writer.Write(append(jsonBytes, '\n')); err != nil {
				return errors.Wrap(err, "failed to write to file")
			}

			totalExported++
			if totalExported%5000 == 0 {
				log.Infof("exported %d txs...", totalExported)
			}
		}

		offset += len(txs)

		if len(txs) < batchSize {
			break
		}
	}

	if err := writer.Flush(); err != nil {
		return errors.Wrap(err, "failed to flush writer")
	}

	log.Infof("exported %d txs to %s", totalExported, outputFile)
	return nil
}

func NewExportTxsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export-txs",
		Short: "Export signed transactions to JSONL file",
		Long:  "Export pre-generated signed transactions from DB to JSONL format for use with wrk",
		RunE:  exportTxsRun,
	}
	cmd.Flags().StringP("output", "o", "workload.jsonl", "output file path")
	cmd.Flags().IntP("batch-size", "b", 5000, "batch size to fetch")
	cmd.Flags().StringP("status", "s", "pending", "transaction status to export")
	return cmd
}
