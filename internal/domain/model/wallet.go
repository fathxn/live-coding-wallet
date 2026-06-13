package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Wallet struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	UserID    string    `gorm:"uniqueIndex:idx_user_currency;type:varchar(100);not null" json:"user_id"`
	Currency  string    `gorm:"uniqueIndex:idx_user_currency;type:varchar(20);not null" json:"currency"`
	Balance   float64   `gorm:"type:bigint;default:0" json:"balance"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (w *Wallet) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}
