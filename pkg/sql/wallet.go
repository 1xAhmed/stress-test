package sql

import (
	"context"

	"gorm.io/gorm"
)

type Wallet struct {
	ID         uint   `gorm:"primarykey"`
	Address    string `gorm:"uniqueIndex,not null,size:42"`
	PrivateKey string `gorm:"privateKey,not null,size:255"`

	ReceivedNativeCount uint `gorm:"received_native_count,not null,default:0"`
	SentErcCount        uint `gorm:"sent_erc_count,not null,default:0"`
}

func (c *Wallet) TableName() string {
	return "wallets"
}

func (r *Repository) FindWalletByAddress(ctx context.Context, address string) (*Wallet, error) {
	var wallet Wallet
	err := db.Where("address = ?", address).First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &wallet, nil
}

func (r *Repository) FindWalletsByTokenID(ctx context.Context, tokenID uint) ([]Wallet, error) {
	var wallets []Wallet
	err := db.Where("token_id = ?", tokenID).Find(&wallets).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return []Wallet{}, nil
	}

	return wallets, nil
}

func (r *Repository) FindWalletNotFounded(ctx context.Context) (*Wallet, error) {
	var wallet Wallet
	err := db.Where("received_native_count = ?", 0).First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &wallet, nil
}

func (r *Repository) FindWalletsFunded(ctx context.Context) ([]Wallet, error) {
	var wallets []Wallet

	err := db.Where("received_native_count > ?", 0).Find(&wallets).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return []Wallet{}, err
	}

	return wallets, nil
}

func (r *Repository) FindWalletWithTxLessThan(ctx context.Context, maxTx int) (*Wallet, error) {
	var wallet Wallet
	err := db.Where("sent_erc_count < ?", maxTx).Order("rand()").First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &wallet, nil
}

func (r *Repository) FindRandomWallet(ctx context.Context, id uint) (*Wallet, error) {
	var wallet Wallet
	err := db.Where("id != ?", id).Order("rand()").First(&wallet).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &wallet, nil
}

func (r *Repository) InsertWallet(ctx context.Context, wallet *Wallet) error {
	return db.Create(wallet).Error
}

func (r *Repository) IncreaseReceivedNativeCount(ctx context.Context, wallet *Wallet) error {
	return db.Model(wallet).Update("received_native_count", gorm.Expr("received_native_count + ?", 1)).Error
}

func (r *Repository) IncreaseSentErcCount(ctx context.Context, wallet *Wallet) error {
	return db.Model(wallet).Update("sent_erc_count", gorm.Expr("sent_erc_count + ?", 1)).Error
}
