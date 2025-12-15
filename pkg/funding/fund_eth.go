package funding

import (
	"context"
	"math/big"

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

		log.Infof("funding wallet %s from native wallet %s", wallet.Address, config.MasterWalletAddress)
		if err := web3.TransferFromNative(ctx, wallet, amount); err != nil {
			return errors.Wrap(err, "failed to transfer from native wallet")
		}

		if err := repo.IncreaseReceivedNativeCount(ctx, wallet); err != nil {
			return errors.Wrap(err, "failed to increase received native count")
		}

		currentCount++
	}

	return nil
}
