package domain

import (
	"context"
	"live-coding/internal/domain/dto"
)

type WalletUsecase interface {
	CreateWallet(ctx context.Context, userID string, currency string) (dto.ResponseCreateWallet, error)
}
