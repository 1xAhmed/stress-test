package cli

import (
	"context"
	"math/big"
	"math/rand"
	"sync"
	"time"

	"github.com/ethernitychain/stress-test/pkg/eth"
	"github.com/ethernitychain/stress-test/pkg/sql"
	"github.com/spf13/cobra"
	"github.com/starclusterteam/go-starbox/errors"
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

func generateTxsRun(cmd *cobra.Command, _ []string) error {
	count, _ := cmd.Flags().GetInt("count")
	concurrency, _ := cmd.Flags().GetInt("concurrency")
	minAmount, _ := cmd.Flags().GetFloat64("min-amount")
	maxAmount, _ := cmd.Flags().GetFloat64("max-amount")
	contentionModel, _ := cmd.Flags().GetString("contention")
	hotAccountCount, _ := cmd.Flags().GetInt("hot-accounts")
	hotRatio, _ := cmd.Flags().GetFloat64("hot-ratio")
	log.Infof("Starting transaction generation: count=%d, concurrency=%d, model=%s", count, concurrency, contentionModel)

	ctx := context.Background()
	repo := sql.NewRepository()
	web3, err := eth.NewETHClient()
	if err != nil {
		return errors.Wrap(err, "failed to create web3 client")
	}
	wallets, err := repo.FindWalletsFunded(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to get funded wallets")
	}
	if len(wallets) < 2 {
		return errors.New("need at least 2 funded wallets")
	}
	log.Infof("Found %d funded wallets, fetching nonces in parallel (concurrency=%d)...", len(wallets), concurrency)

	// Track unique senders that need funding
	sendersNeedingFunding := make(map[string]bool)
	nonceByAddr := make(map[string]uint64)
	var nonceMtx sync.Mutex

	// Fetch nonces in parallel
	nonceSem := make(chan struct{}, concurrency)
	var nonceWg sync.WaitGroup
	nonceFetched := 0

	for idx, w := range wallets {
		nonceWg.Add(1)
		go func(wallet sql.Wallet, index int) {
			defer nonceWg.Done()
			nonceSem <- struct{}{}
			defer func() { <-nonceSem }()

			n, err := web3.PendingNonce(ctx, wallet.Address)
			if err != nil {
				log.Errorf("failed to get nonce for %s: %v", wallet.Address, err)
				return
			}

			nonceMtx.Lock()
			nonceByAddr[wallet.Address] = n
			nonceFetched++
			if nonceFetched%500 == 0 {
				log.Infof("Fetched nonces for %d/%d wallets", nonceFetched, len(wallets))
			}
			nonceMtx.Unlock()
		}(w, idx)
	}

	nonceWg.Wait()
	log.Infof("Finished fetching all %d nonces, starting transaction generation...", len(nonceByAddr))

	rand.Seed(time.Now().UnixNano())

	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	var mtx sync.Mutex
	gen := 0
	fail := 0

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Select sender/receiver based on contention model
			var from, to *sql.Wallet

			if contentionModel == "hot" {
				// 10% hot accounts, 90% random
				if idx%100 < int(hotRatio*100) {
					// Hot transaction
					from = &wallets[idx%hotAccountCount]
					to = &wallets[(idx+1)%len(wallets)]
				} else {
					// Random transaction
					from = &wallets[idx%len(wallets)]
					to = &wallets[(idx+1)%len(wallets)]
				}
			} else {
				// Pure random
				from = &wallets[idx%len(wallets)]
				to = &wallets[(idx+1)%len(wallets)]
			}

			if to.Address == from.Address {
				to = &wallets[(idx+2)%len(wallets)]
			}

			randomFactor := rand.Float64() // 0.0 to 1.0
			amt := minAmount + (maxAmount-minAmount)*randomFactor
			wei := new(big.Int).SetUint64(uint64(amt * 1e18))

			// Get nonce WITHOUT calling network (offline)
			mtx.Lock()
			nonce := nonceByAddr[from.Address]
			nonceByAddr[from.Address]++
			mtx.Unlock()

			// Sign with specific nonce
			raw, signedTx, err := web3.GenerateSignedETHTransferWithNonce(ctx, from, to, wei, nonce)
			if err != nil {
				log.Errorf("generate tx failed: %v", err)
				mtx.Lock()
				fail++
				mtx.Unlock()
				return
			}

			// Track which wallets need funding (for Phase 2)
			mtx.Lock()
			sendersNeedingFunding[from.Address] = true
			mtx.Unlock()

			record := &sql.SignedTransaction{
				FromAddress:  from.Address,
				ToAddress:    to.Address,
				Nonce:        signedTx.Nonce(),
				SignedTxData: raw,
				Hash:         signedTx.Hash().Hex(),
				GasPrice:     signedTx.GasPrice().String(),
				GasLimit:     signedTx.Gas(),
				Value:        signedTx.Value().String(),
				Status:       "pending",
			}

			if err := repo.InsertSignedTransaction(ctx, record); err != nil {
				log.Errorf("store tx failed: %v", err)
				mtx.Lock()
				fail++
				mtx.Unlock()
				return
			}

			mtx.Lock()
			gen++
			if gen%10000 == 0 {
				log.Infof("generated %d txs", gen)
			}
			mtx.Unlock()
		}(i)
	}

	wg.Wait()

	// Output which senders need funding
	log.Infof("generated=%d failed=%d", gen, fail)
	log.Infof("senders requiring funding: %d", len(sendersNeedingFunding))
	for sender := range sendersNeedingFunding {
		log.Infof("fund this sender: %s", sender)
	}

	return nil
}

func NewGenerateTxsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate-txs",
		Short: "Generate and store signed ETH transactions (OFFLINE)",
		Long:  "Pre-generate all transactions offline without hitting network. Only nonce is fetched once.",
		RunE:  generateTxsRun,
	}
	cmd.Flags().IntP("count", "c", 100000, "number of txs to generate")
	cmd.Flags().IntP("concurrency", "n", 50, "concurrency")
	cmd.Flags().Float64P("min-amount", "m", 0.0001, "min amount")
	cmd.Flags().Float64P("max-amount", "M", 0.001, "max amount")
	// ...existing code...
	// Fix: change shorthand for "contention" to avoid -m collision
	// was: cmd.Flags().StringP("contention", "m", "random", "contention model: random|hot")
	cmd.Flags().StringP("contention", "t", "random", "contention model: random|hot")
	cmd.Flags().IntP("hot-accounts", "a", 100, "hot account count")
	cmd.Flags().Float64P("hot-ratio", "r", 0.1, "hot transaction ratio (0.0-1.0)")
	return cmd
}
