package sql

import "context"

type Transaction struct {
	ID           uint   `gorm:"primarykey"`
	FromWalletID uint   `gorm:"from_wallet_id,not null"`
	Hash         string `gorm:"uniqueIndex,not null,size:66"`
	From         string `gorm:"from,not null,size:42"`
	To           string `gorm:"to,not null,size:42"`
	Value        string `gorm:"value,not null,size:66"`
	Contract     string `gorm:"contract,not null,size:42"`
}

func (c *Transaction) TableName() string {
	return "transactions"
}

func (r *Repository) InsertTransaction(ctx context.Context, transaction *Transaction) error {
	return db.Create(transaction).Error
}
