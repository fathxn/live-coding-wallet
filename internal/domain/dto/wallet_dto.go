package dto

type RequestCreateWallet struct {
	UserID   string `json:"user_id"`
	Currency string `json:"currency"`
}

type ResponseCreateWallet struct {
	ID       string  `json:"id"`
	UserID   string  `json:"user_id"`
	Currency string  `json:"currency"`
	Balance  float64 `json:"balance"`
}

type ResponseGetWallet struct {
	WalletID string  `json:"wallet_id"`
	Currency string  `json:"currency"`
	Balance  float64 `json:"balance"`
}
