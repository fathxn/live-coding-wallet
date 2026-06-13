package repository

import (
	"context"
	"errors"

	"live-coding/internal/domain"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) domain.TransactionRepository {
	return &transactionRepository{
		db: db,
	}
}

func (r *transactionRepository) Create(ctx context.Context, tx *model.Transaction) error {
	db := GetTx(ctx, r.db)
	return db.WithContext(ctx).Create(tx).Error
}

func (r *transactionRepository) GetByWalletID(ctx context.Context, walletID uuid.UUID, page int, limit int) ([]model.Transaction, error) {
	var txs []model.Transaction
	db := GetTx(ctx, r.db)

	offset := (page - 1) * limit
	if err := db.WithContext(ctx).Where("wallet_id = ?", walletID).Order("created_at desc").Limit(limit).Offset(offset).Find(&txs).Error; err != nil {
		return nil, err
	}
	return txs, nil
}

func (r *transactionRepository) GetByReferenceID(ctx context.Context, referenceID string) (*model.Transaction, error) {
	var tx model.Transaction
	db := GetTx(ctx, r.db)

	if err := db.WithContext(ctx).Where("reference_id = ?", referenceID).First(&tx).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &tx, nil
}
