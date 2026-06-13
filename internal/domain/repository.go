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
	Create(ctx context.Context, wallet *model.Wallet) error
	GetByID(ctx context.Context, walletId uuid.UUID) (*model.Wallet, error)
}
