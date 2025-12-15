package loop

import (
	"context"
	"math"
	"math/big"
	"math/rand"
	"sync"
	"time"

	"github.com/ethernitychain/stress-test/pkg/eth"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/starclusterteam/go-starbox/errors"
	"github.com/starclusterteam/go-starbox/log"
)

type Loop interface {
	Run(ctx context.Context) error
}

type loop struct {
	mtx             *sync.Mutex
	web3            eth.EthereumClient
	repo            sql.Interface
	minAmount       float64
	maxAmount       float64
	concurrency     int
	walletByAddress map[string]*sql.Wallet
	walletAvailable map[string]bool
}

func New(concurrency int, minAmount, maxAmount float64) (Loop, error) {
	web3, err := eth.NewETHClient()
	if err != nil {
		return nil, errors.Wrap(err, "failed to create web3 client")
	}

	repo := sql.NewRepository()

	availableWallets, err := repo.FindWalletsFunded(context.Background())
	if err != nil {
		return nil, errors.Wrap(err, "failed to get available wallets")
	}

	walletByAddress := make(map[string]*sql.Wallet)
	walletAvailable := make(map[string]bool)

	for _, wallet := range availableWallets {
		walletByAddress[wallet.Address] = &wallet
		walletAvailable[wallet.Address] = true
	}

	return &loop{
		mtx:             &sync.Mutex{},
		web3:            web3,
		repo:            repo,
		concurrency:     concurrency,
		minAmount:       minAmount,
		maxAmount:       maxAmount,
		walletByAddress: walletByAddress,
		walletAvailable: walletAvailable,
	}, nil
}

func (l *loop) Run(ctx context.Context) error {
	for i := 0; i < l.concurrency; i++ {
		go l.runGoroutine(ctx)
	}

	<-ctx.Done()

	return nil
}

func (l *loop) runGoroutine(ctx context.Context) {
	for {
		if err := l.transferETH(ctx); err != nil {
			log.Errorf("failed to transfer ETH: %v", err)
			time.Sleep(1 * time.Second)
		}
	}
}

func (l *loop) transferETH(ctx context.Context) error {
	time.Sleep(l.randomSleep())

	wallet, err := l.getWallet()
	if err != nil {
		return errors.Wrap(err, "failed to get wallet")
	}
	defer l.releaseWallet(wallet)

	anotherWallet, err := l.repo.FindRandomWallet(ctx, wallet.ID)
	if err != nil {
		return errors.Wrap(err, "failed to get another wallet")
	}

	amount, err := l.getRandomAmount()
	if err != nil {
		return errors.Wrap(err, "failed to get random amount")
	}

	if err := l.web3.TransferETH(ctx, wallet, anotherWallet, amount); err != nil {
		return errors.Wrap(err, "failed to transfer from native")
	}

	return nil
}

func (l *loop) getWallet() (*sql.Wallet, error) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	for {
		for address, available := range l.walletAvailable {
			if available {
				l.walletAvailable[address] = false
				return l.walletByAddress[address], nil
			}
		}

		log.Errorf("no available wallet")
		time.Sleep(1 * time.Second)
	}
}

func (l *loop) releaseWallet(wallet *sql.Wallet) {
	l.mtx.Lock()
	defer l.mtx.Unlock()

	l.walletAvailable[wallet.Address] = true
}

func (l *loop) getRandomAmount() (*big.Int, error) {
	amount := l.minAmount + rand.Float64()*(l.maxAmount-l.minAmount)

	// cast to 6 decimals
	amount = math.Round(amount*1e6) / 1e6

	return new(big.Int).SetUint64(uint64(amount * 1e18)), nil
}

func (l *loop) randomSleep() time.Duration {
	return time.Duration(rand.Intn(2000)) * time.Millisecond
}
