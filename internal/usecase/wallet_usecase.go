package usecase

import (
	"context"

	"live-coding/internal/domain"
	"live-coding/internal/domain/dto"
	"live-coding/internal/domain/model"

	"github.com/google/uuid"
)

type walletUsecase struct {
	atomicRepo      domain.AtomicRepository
	walletRepo      domain.WalletRepository
	transactionRepo domain.TransactionRepository
}

func NewWalletUsecase(
	atomicRepo domain.AtomicRepository,
	walletRepo domain.WalletRepository,
	transactionRepo domain.TransactionRepository,
) domain.WalletUsecase {
	return &walletUsecase{
		atomicRepo:      atomicRepo,
		walletRepo:      walletRepo,
		transactionRepo: transactionRepo,
	}
}

func (u *walletUsecase) CreateWallet(ctx context.Context, userID string, currency string) (*model.Wallet, error) {
	// Validasi input wajib
	if userID == "" {
		return nil, domain.ErrEmptyUserID
	}
	if currency == "" {
		return nil, domain.ErrEmptyCurrency
	}

	existing, err := u.walletRepo.GetByUserIDAndCurrency(ctx, userID, currency)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, domain.ErrWalletAlreadyExists
	}

	wallet := &model.Wallet{
		UserID:   userID,
		Currency: currency,
		Balance:  0,
	}
	err = u.walletRepo.Create(ctx, wallet)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (u *walletUsecase) Deposit(ctx context.Context, walletID uuid.UUID, amount float64, referenceID string, description string) (*model.Transaction, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	var savedTx *model.Transaction

	err := u.atomicRepo.Atomic(ctx, func(txCtx context.Context) error {
		existingTx, err := u.transactionRepo.GetByReferenceID(txCtx, referenceID)
		if err != nil {
			return err
		}
		if existingTx != nil {
			return domain.ErrDuplicateReference
		}

		wallet, err := u.walletRepo.GetByIDWithLock(txCtx, walletID)
		if err != nil {
			return err
		}

		newBalance := wallet.Balance + amount
		if err := u.walletRepo.UpdateBalance(txCtx, walletID, newBalance); err != nil {
			return err
		}

		t := &model.Transaction{
			WalletID:    walletID,
			ReferenceID: referenceID,
			Amount:      amount,
			Type:        "DEPOSIT",
			Status:      "SUCCESS",
			Description: description,
		}
		if err := u.transactionRepo.Create(txCtx, t); err != nil {
			return err
		}

		savedTx = t
		return nil
	})

	if err != nil {
		return nil, err
	}
	return savedTx, nil
}

func (u *walletUsecase) Withdraw(ctx context.Context, walletID uuid.UUID, amount float64, referenceID string, description string) (*model.Transaction, error) {
	if amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	var savedTx *model.Transaction

	err := u.atomicRepo.Atomic(ctx, func(txCtx context.Context) error {
		existingTx, err := u.transactionRepo.GetByReferenceID(txCtx, referenceID)
		if err != nil {
			return err
		}
		if existingTx != nil {
			return domain.ErrDuplicateReference
		}

		wallet, err := u.walletRepo.GetByIDWithLock(txCtx, walletID)
		if err != nil {
			return err
		}

		if wallet.Balance < amount {
			return domain.ErrInsufficientBalance
		}

		newBalance := wallet.Balance - amount
		if err := u.walletRepo.UpdateBalance(txCtx, walletID, newBalance); err != nil {
			return err
		}

		t := &model.Transaction{
			WalletID:    walletID,
			ReferenceID: referenceID,
			Amount:      amount,
			Type:        "WITHDRAW",
			Status:      "SUCCESS",
			Description: description,
		}
		if err := u.transactionRepo.Create(txCtx, t); err != nil {
			return err
		}

		savedTx = t
		return nil
	})

	if err != nil {
		return nil, err
	}
	return savedTx, nil
}

func (u *walletUsecase) GetBalance(ctx context.Context, walletID uuid.UUID) (*model.Wallet, error) {
	wallet, err := u.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (u *walletUsecase) GetHistory(ctx context.Context, walletID uuid.UUID, page int, limit int) (*dto.HistoryResponse, error) {
	_, err := u.walletRepo.GetByID(ctx, walletID)
	if err != nil {
		return nil, err
	}

	txs, err := u.transactionRepo.GetByWalletID(ctx, walletID, page, limit)
	if err != nil {
		return nil, err
	}

	items := make([]dto.HistoryItem, 0)
	for _, t := range txs {
		items = append(items, dto.HistoryItem{
			ID:          t.ID.String(),
			Type:        t.Type,
			Amount:      t.Amount,
			ReferenceID: t.ReferenceID,
			Status:      t.Status,
			CreatedAt:   t.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	return &dto.HistoryResponse{
		WalletID: walletID.String(),
		Items:    items,
		Page:     page,
		Limit:    limit,
	}, nil
}
