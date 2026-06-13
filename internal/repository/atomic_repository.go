package repository

import (
	"context"
	"live-coding/internal/domain"

	"gorm.io/gorm"
)

type atomicRepository struct {
	db *gorm.DB
}

func NewAtomicRepository(db *gorm.DB) domain.AtomicRepository {
	return &atomicRepository{
		db: db,
	}
}

type txKey struct{}

func (r *atomicRepository) Atomic(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	})
}

func GetTx(ctx context.Context, fallback *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}

	return fallback
}
