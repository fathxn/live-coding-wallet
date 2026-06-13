package domain

import "errors"

var (
	ErrWalletNotFound      = errors.New("wallet not found")
	ErrInsufficientBalance = errors.New("insufficient balance")
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrWalletAlreadyExists = errors.New("wallet already exists for this user and currency")
	ErrDuplicateReference  = errors.New("transaction with this reference ID already exists")
	ErrEmptyCurrency       = errors.New("currency is required")
	ErrEmptyUserID         = errors.New("user ID is required")
)
