package usecase

import (
	"context"
	"live-coding/internal/domain"
	"live-coding/internal/domain/dto"
	"live-coding/internal/domain/model"
)

type walletUsecase struct {
	atomicRepository domain.AtomicRepository
	walletRepository domain.WalletRepository
}

func NewWalletUsecase(
	atomicRepository domain.AtomicRepository,
	walletRepository domain.WalletRepository,
) domain.WalletUsecase {
	return &walletUsecase{
		atomicRepository: atomicRepository,
		walletRepository: walletRepository,
	}
}

func (u *walletUsecase) CreateWallet(ctx context.Context, userID string, currency string) (dto.ResponseCreateWallet, error) {
	wallet := &model.Wallet{
		UserID:   userID,
		Balance:  0.0,
		Currency: currency,
	}

	err := u.walletRepository.Create(ctx, wallet)
	if err != nil {
		return dto.ResponseCreateWallet{}, err
	}

	return dto.ResponseCreateWallet{
		UserID:   userID,
		Currency: currency,
		Balance:  0.0,
	}, nil
}
