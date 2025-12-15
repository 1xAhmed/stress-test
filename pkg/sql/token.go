package sql

import (
	"context"

	"gorm.io/gorm"
)

type Token struct {
	ID     uint   `gorm:"primarykey"`
	Name   string `gorm:"uniqueIndex,not null,size:20"`
	Symbol string `gorm:"uniqueIndex,not null,size:10"`

	Address string `gorm:"uniqueIndex,not null,size:42"`
	Network string `gorm:"network,not null,size:10"`
	Owner   string `gorm:"owner,not null,size:42"`
}

func (c *Token) TableName() string {
	return "tokens"
}

func (r *Repository) FindTokenByAddress(ctx context.Context, address string) (*Token, error) {
	var token Token
	err := db.Where("address = ?", address).First(&token).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &token, nil
}

func (r *Repository) FindTokenByOwner(ctx context.Context, owner string) (*Token, error) {
	var token Token
	err := db.Where("owner = ?", owner).First(&token).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &token, nil
}

func (r *Repository) FindTokenById(ctx context.Context, id uint) (*Token, error) {
	var token Token
	err := db.Where("id = ?", id).First(&token).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, err
	} else if err == gorm.ErrRecordNotFound {
		return nil, nil
	}

	return &token, nil
}

func (r *Repository) InsertToken(ctx context.Context, token *Token) error {
	return db.Create(token).Error
}
