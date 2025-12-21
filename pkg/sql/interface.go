package sql

import (
	"context"
	"time"
)

type Interface interface {
	Init(ctx context.Context) error
	CreateIndexes(ctx context.Context) error

	// Token
	FindTokenById(ctx context.Context, id uint) (*Token, error)
	FindTokenByAddress(ctx context.Context, address string) (*Token, error)
	FindTokenByOwner(ctx context.Context, owner string) (*Token, error)
	InsertToken(ctx context.Context, token *Token) error

	// Wallet
	FindWalletByAddress(ctx context.Context, address string) (*Wallet, error)
	FindWalletsByTokenID(ctx context.Context, tokenID uint) ([]Wallet, error)
	FindWalletNotFounded(ctx context.Context) (*Wallet, error)
	FindWalletsFunded(ctx context.Context) ([]Wallet, error)
	FindWalletWithTxLessThan(ctx context.Context, maxTx int) (*Wallet, error)
	FindRandomWallet(ctx context.Context, id uint) (*Wallet, error)
	InsertWallet(ctx context.Context, wallet *Wallet) error
	IncreaseReceivedNativeCount(ctx context.Context, wallet *Wallet) error
	IncreaseSentErcCount(ctx context.Context, wallet *Wallet) error

	// Transaction
	InsertTransaction(ctx context.Context, transaction *Transaction) error
	// SignedTransaction
	InsertSignedTransaction(ctx context.Context, tx *SignedTransaction) error
	FindSignedTransactionsByStatus(ctx context.Context, status string, limit int) ([]SignedTransaction, error)
	UpdateSignedTransactionStatus(ctx context.Context, id uint, status string) error
	UpdateSignedTransactionStatusBatch(ctx context.Context, ids []uint, status string) error
	MarkSignedTransactionSent(ctx context.Context, id uint, sentAt time.Time) error
	FindAllSignedTransactionsByStatus(ctx context.Context, status string) ([]SignedTransaction, error)
}
