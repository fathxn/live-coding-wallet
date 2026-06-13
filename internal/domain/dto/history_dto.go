package dto

type HistoryItem struct {
	ID          string  `json:"id"`
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	ReferenceID string  `json:"reference_id"`
	Status      string  `json:"status"`
	CreatedAt   string  `json:"created_at"`
}

type HistoryResponse struct {
	WalletID string        `json:"wallet_id"`
	Items    []HistoryItem `json:"items"`
	Page     int           `json:"page"`
	Limit    int           `json:"limit"`
}
