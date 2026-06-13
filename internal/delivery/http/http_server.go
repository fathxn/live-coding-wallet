package http_server

import (
	http_handler "live-coding/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter(walletHandler *http_handler.WalletHandler) *gin.Engine {
	r := gin.Default()

	walletRoutes := r.Group("/wallets")
	{
		walletRoutes.POST("", walletHandler.CreateWallet)
		walletRoutes.GET("/:wallet_id/balance", walletHandler.GetBalance)
		walletRoutes.POST("/:wallet_id/deposit", walletHandler.Deposit)
		walletRoutes.POST("/:wallet_id/withdraw", walletHandler.Withdraw)
		walletRoutes.GET("/:wallet_id/transactions", walletHandler.GetHistory)
	}

	return r
}
