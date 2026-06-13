package repository

import (
	"context"
	"errors"
	"live-coding/internal/domain"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) domain.WalletRepository {
	return &walletRepository{
		db: db,
	}
}

func (r *walletRepository) Create(ctx context.Context, wallet *model.Wallet) error {
	db := GetTx(ctx, r.db)
	return db.WithContext(ctx).Create(wallet).Error
}

func (r *walletRepository) GetByID(ctx context.Context, walletId uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).First(&wallet, " id = ?", walletId).Error; err != nil {
		return nil, errors.New("wallet not found")
	}

	return &wallet, nil
}
