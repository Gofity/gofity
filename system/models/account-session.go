package models

import (
	"time"

	"gorm.io/gorm"
)

type AccountSession struct {
	RowID

	AccountID uint64     `json:"accountId" gorm:"index;column:accountId;not null"`
	Account   *Account   `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	DeviceID  uint64     `json:"deviceId" gorm:"index;column:deviceId;not null"`
	Device    *Device    `json:"device" gorm:"foreignKey:DeviceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Token     string     `json:"token" gorm:"uniqueIndex;column:token;size:150;not null"`
	IsActive  bool       `json:"isActive" gorm:"index;column:isActive;not null;default:true"`
	ExpiredAt *time.Time `json:"expiredAt" gorm:"index;column:expiredAt"`
	Expiry    time.Time  `json:"expiry" gorm:"index;column:expiry"`

	Timestamps
}

func (x *AccountSession) PreloadAccount(db *gorm.DB) *gorm.DB {
	return db
}

func (x *AccountSession) PreloadDevice(db *gorm.DB) *gorm.DB {
	return db
}
