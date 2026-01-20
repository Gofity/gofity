package models

import (
	"time"

	"gorm.io/gorm"
)

type AccountRecovery struct {
	AccountID uint64    `json:"accountId" gorm:"primaryKey;column:accountId"`
	Account   *Account  `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Token     string    `json:"token" gorm:"uniqueIndex;column:token;size:250;not null"`
	ExpiresAt time.Time `json:"expiresAt" gorm:"index;column:expiresAt"`

	Timestamps
}

func (x *AccountRecovery) PreloadAccount(db *gorm.DB) *gorm.DB {
	return db
}
