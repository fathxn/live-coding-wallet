package domain

import (
	"context"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
)

type AtomicRepository interface {
	Atomic(ctx context.Context, fn func(ctx context.Context) error) error
}

type WalletRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
	GetByIDWithLock(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
	GetByUserID(ctx context.Context, userID string) (*model.Wallet, error)
	GetByUserIDAndCurrency(ctx context.Context, userID string, currency string) (*model.Wallet, error)
	Create(ctx context.Context, wallet *model.Wallet) error
	UpdateBalance(ctx context.Context, walletID uuid.UUID, amount float64) error
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *model.Transaction) error
	GetByWalletID(ctx context.Context, walletID uuid.UUID, page int, limit int) ([]model.Transaction, error)
	GetByReferenceID(ctx context.Context, referenceID string) (*model.Transaction, error)
}
