package http_handler

import (
	"errors"
	"live-coding/internal/domain"
	"live-coding/internal/domain/dto"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler struct {
	walletUsecase domain.WalletUsecase
}

func NewWalletHandler(walletUsecase domain.WalletUsecase) *WalletHandler {
	return &WalletHandler{
		walletUsecase: walletUsecase,
	}
}

func mapErrorToHTTP(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrWalletNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrInsufficientBalance),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrWalletAlreadyExists),
		errors.Is(err, domain.ErrDuplicateReference),
		errors.Is(err, domain.ErrEmptyCurrency),
		errors.Is(err, domain.ErrEmptyUserID):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

func (h *WalletHandler) CreateWallet(c *gin.Context) {
	var req dto.RequestCreateWallet
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	wallet, err := h.walletUsecase.CreateWallet(c.Request.Context(), req.UserID, req.Currency)
	if err != nil {
		mapErrorToHTTP(c, err)
		return
	}

	c.JSON(http.StatusCreated, dto.ResponseCreateWallet{
		ID:       wallet.ID.String(),
		UserID:   wallet.UserID,
		Currency: wallet.Currency,
		Balance:  wallet.Balance,
	})
}

func (h *WalletHandler) Deposit(c *gin.Context) {
	walletIDStr := c.Param("wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid wallet UUID format"})
		return
	}

	var req dto.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.walletUsecase.Deposit(c.Request.Context(), walletID, req.Amount, req.ReferenceID, req.Description)
	if err != nil {
		mapErrorToHTTP(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.TransactionResponse{
		TransactionID: tx.ID.String(),
		WalletID:      tx.WalletID.String(),
		Type:          tx.Type,
		Amount:        tx.Amount,
		Status:        tx.Status,
	})
}

func (h *WalletHandler) Withdraw(c *gin.Context) {
	walletIDStr := c.Param("wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid wallet UUID format"})
		return
	}

	var req dto.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tx, err := h.walletUsecase.Withdraw(c.Request.Context(), walletID, req.Amount, req.ReferenceID, req.Description)
	if err != nil {
		mapErrorToHTTP(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.TransactionResponse{
		TransactionID: tx.ID.String(),
		WalletID:      tx.WalletID.String(),
		Type:          tx.Type,
		Amount:        tx.Amount,
		Status:        tx.Status,
	})
}

func (h *WalletHandler) GetBalance(c *gin.Context) {
	walletIDStr := c.Param("wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid wallet UUID format"})
		return
	}

	wallet, err := h.walletUsecase.GetBalance(c.Request.Context(), walletID)
	if err != nil {
		mapErrorToHTTP(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.ResponseGetWallet{
		WalletID: wallet.ID.String(),
		Currency: wallet.Currency,
		Balance:  wallet.Balance,
	})
}

func (h *WalletHandler) GetHistory(c *gin.Context) {
	walletIDStr := c.Param("wallet_id")
	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid wallet UUID format"})
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "10")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	history, err := h.walletUsecase.GetHistory(c.Request.Context(), walletID, page, limit)
	if err != nil {
		mapErrorToHTTP(c, err)
		return
	}

	c.JSON(http.StatusOK, history)
}
