package models

import (
	"time"

	"gorm.io/gorm"
)

type DeviceStore struct {
	RowID

	DeviceID uint64    `json:"deviceId" gorm:"index;uniqueIndex:device_unique;column:deviceId;not null"`
	Device   *Device   `json:"device" gorm:"foreignKey:DeviceID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Name     string    `json:"name" gorm:"column:name;index;uniqueIndex:device_unique;size:100;not null"`
	Value    string    `json:"value" gorm:"column:value;index;type:longtext;not null"`
	Expiry   time.Time `json:"expiry" gorm:"index;column:expiry"`

	Timestamps
}

func (x *DeviceStore) PreloadDevice(db *gorm.DB) *gorm.DB {
	return db
}
