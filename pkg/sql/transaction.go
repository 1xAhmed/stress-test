package sql

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	ID           uint   `gorm:"primarykey"`
	FromWalletID uint   `gorm:"from_wallet_id,not null"`
	Hash         string `gorm:"uniqueIndex,not null,size:66"`
	From         string `gorm:"from,not null,size:42"`
	To           string `gorm:"to,not null,size:42"`
	Value        string `gorm:"value,not null,size:66"`
	Contract     string `gorm:"contract,not null,size:42"`
}

type SignedTransaction struct {
	ID           uint   `gorm:"primarykey"`
	FromAddress  string `gorm:"index;not null;size:42"`
	ToAddress    string `gorm:"index;not null;size:42"`
	Nonce        uint64 `gorm:"index;not null"`
	SignedTxData string `gorm:"type:longtext;not null"`
	Hash         string `gorm:"uniqueIndex;not null;size:66"`
	GasPrice     string `gorm:"not null;size:80"`
	GasLimit     uint64 `gorm:"not null"`
	Value        string `gorm:"not null;size:80"`
	Status       string `gorm:"index;not null;default:'pending'"`
	CreatedAt    time.Time
	SentAt       *time.Time
}

func (c *SignedTransaction) TableName() string {
	return "signed_transactions"
}

func (r *Repository) InsertSignedTransaction(ctx context.Context, tx *SignedTransaction) error {
	return db.Create(tx).Error
}

func (r *Repository) FindSignedTransactionsByStatus(ctx context.Context, status string, limit int) ([]SignedTransaction, error) {
	var txs []SignedTransaction
	err := db.Where("status = ?", status).Limit(limit).Order("id ASC").Find(&txs).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return txs, nil
}

func (r *Repository) UpdateSignedTransactionStatus(ctx context.Context, id uint, status string) error {
	return db.Model(&SignedTransaction{}).Where("id = ?", id).Update("status", status).Error
}

func (r *Repository) UpdateSignedTransactionStatusBatch(ctx context.Context, ids []uint, status string) error {
	return db.Model(&SignedTransaction{}).Where("id IN ?", ids).Update("status", status).Error
}

func (r *Repository) MarkSignedTransactionSent(ctx context.Context, id uint, sentAt time.Time) error {
	return db.Model(&SignedTransaction{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":  "sent",
			"sent_at": sentAt,
		}).Error
}
func (c *Transaction) TableName() string {
	return "transactions"
}

func (r *Repository) InsertTransaction(ctx context.Context, transaction *Transaction) error {
	return db.Create(transaction).Error
}
