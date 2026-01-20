package models

import "gorm.io/gorm"

type AccountAuth struct {
	AccountID uint64   `json:"accountId" gorm:"primaryKey;column:accountId"`
	Account   *Account `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Password  string   `json:"password" gorm:"column:password;not null"`
	Key       string   `json:"key" gorm:"column:key;not null"`

	Timestamps
}

func (x *AccountAuth) PreloadAccount(db *gorm.DB) *gorm.DB {
	return db
}
