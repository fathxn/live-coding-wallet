package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	WalletID    uuid.UUID `gorm:"type:uuid;index;not null" json:"wallet_id"`
	ReferenceID string    `gorm:"uniqueIndex;type:varchar(100);not null" json:"reference_id"`
	Amount      float64   `gorm:"type:bigint;not null" json:"amount"`
	Type        string    `gorm:"type:varchar(20);not null" json:"type"`
	Status      string    `gorm:"type:varchar(20);not null" json:"status"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return
}
