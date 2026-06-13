package http_handler

import (
	"live-coding/internal/domain"

	"github.com/gin-gonic/gin"
)

type WalletHandler struct{}

func NewWalletHandler(walletUsecase domain.WalletUsecase) *WalletHandler {
	return &WalletHandler{}
}

func (h *WalletHandler) CreateWallet(c *gin.Context)
