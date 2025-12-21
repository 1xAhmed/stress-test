package sql

import (
	"context"

	"github.com/pkg/errors"
	"github.com/starclusterteam/go-starbox/log"
	"gorm.io/gorm"
)

type Repository struct{}

type TableI interface {
	TableName() string
}

func NewRepository() Interface {
	return &Repository{}
}

func (r *Repository) Init(ctx context.Context) error {
	tables := []TableI{
		&Token{},
		&Wallet{},
		&SignedTransaction{},
	}

	for _, t := range tables {
		if err := db.AutoMigrate(t); err != nil {
			return errors.Wrapf(err, "failed to auto migrate %s", t.TableName())
		}

		log.Infof("Migrated mysql table %s", t.TableName())
	}

	return nil
}

func (r *Repository) CreateIndexes(ctx context.Context) error {
	return nil
}

func (r *Repository) FindAllSignedTransactionsByStatus(ctx context.Context, status string) ([]SignedTransaction, error) {
	var txs []SignedTransaction
	err := db.Where("status = ?", status).Order("id ASC").Find(&txs).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	}
	return txs, nil
}

func (r *Repository) DB() *gorm.DB {
	return db
}
