package domain

import (
	"context"
	"live-coding/internal/domain/dto"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
)

type WalletUsecase interface {
	CreateWallet(ctx context.Context, userID string, currency string) (*model.Wallet, error)
	Deposit(ctx context.Context, walletID uuid.UUID, amount float64, referenceID string, description string) (*model.Transaction, error)
	Withdraw(ctx context.Context, walletID uuid.UUID, amount float64, referenceID string, description string) (*model.Transaction, error)
	GetBalance(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error)
	GetHistory(ctx context.Context, walletID uuid.UUID, page int, limit int) (*dto.HistoryResponse, error)
}
