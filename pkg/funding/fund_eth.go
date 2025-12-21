package funding

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethernitychain/stress-test/pkg/config"
	"github.com/ethernitychain/stress-test/pkg/eth"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/pkg/errors"
	"github.com/starclusterteam/go-starbox/log"
)

func FundETH(ctx context.Context, maxCount int, amount *big.Int) error {
	repo := sql.NewRepository()
	web3, err := eth.NewETHClient()
	if err != nil {
		return errors.Wrap(err, "failed to create web3 client")
	}

	masterAddr := common.HexToAddress(config.MasterWalletAddress)
	currentCount := 0

	for {
		if maxCount > 0 && currentCount >= maxCount {
			break
		}

		wallet, err := repo.FindWalletNotFounded(ctx)
		if err != nil {
			return errors.Wrap(err, "failed to find wallet not founded")
		}

		if wallet == nil {
			log.Infof("all wallets are founded")
			return nil
		}

		// Get the latest nonce before each send
		nonce, err := web3.PendingNonce(ctx, masterAddr.Hex())
		if err != nil {
			return errors.Wrap(err, "failed to get master wallet nonce")
		}

		log.Infof("funding wallet %s from native wallet %s (nonce %d)", wallet.Address, config.MasterWalletAddress, nonce)
		txHash, err := web3.TransferFromNativeWithNonce(ctx, wallet, amount, nonce)
		if err != nil {
			return errors.Wrap(err, "failed to transfer from native wallet")
		}

		// Wait for transaction to be mined before sending the next one
		for {
			receipt, err := web3.GetTransactionReceipt(ctx, txHash)
			if err == nil && receipt != nil && receipt.Status == 1 {
				break
			}
			time.Sleep(1 * time.Second)
		}

		if err := repo.IncreaseReceivedNativeCount(ctx, wallet); err != nil {
			return errors.Wrap(err, "failed to increase received native count")
		}

		currentCount++
	}

	return nil
}
