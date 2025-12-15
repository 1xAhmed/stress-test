package sql

import (
	"context"

	"github.com/pkg/errors"
	"github.com/starclusterteam/go-starbox/log"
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
