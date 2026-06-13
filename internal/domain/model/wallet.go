package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Wallet struct {
	ID       uuid.UUID `gorm:"primaryKey"`
	UserID   string
	Balance  float64
	Currency string
}

func (w *Wallet) BeforeCreate(tx *gorm.DB) (err error) {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return
}
