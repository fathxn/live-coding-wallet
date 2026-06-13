package repository

import (
	"context"
	"errors"

	"live-coding/internal/domain"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) domain.WalletRepository {
	return &walletRepository{
		db: db,
	}
}

func (r *walletRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).First(&wallet, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) GetByIDWithLock(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&wallet, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) GetByUserID(ctx context.Context, userID string) (*model.Wallet, error) {
	var wallet model.Wallet
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).Where("user_id = ?", userID).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrWalletNotFound
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) GetByUserIDAndCurrency(ctx context.Context, userID string, currency string) (*model.Wallet, error) {
	var wallet model.Wallet
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).Where("user_id = ? AND currency = ?", userID, currency).First(&wallet).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) Create(ctx context.Context, wallet *model.Wallet) error {
	db := GetTx(ctx, r.db)
	return db.WithContext(ctx).Create(wallet).Error
}

func (r *walletRepository) UpdateBalance(ctx context.Context, walletID uuid.UUID, amount float64) error {
	db := GetTx(ctx, r.db)
	return db.WithContext(ctx).Model(&model.Wallet{}).Where("id = ?", walletID).Update("balance", amount).Error
}
