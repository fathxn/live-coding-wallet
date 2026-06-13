package http_server

import (
	http_handler "live-coding/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter(walletHandler *http_handler.WalletHandler) *gin.Engine {
	r := gin.Default()

	r.POST("/wallets", walletHandler.CreateWallet)

	return r
}
