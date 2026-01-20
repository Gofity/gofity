package models

import (
	"time"

	"gorm.io/gorm"
)

type RowID struct {
	ID uint64 `json:"id" gorm:"primaryKey;column:id;autoIncrement"`
}

type SoftDelete struct {
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index;column:deletedAt"`
}

type Timestamps struct {
	CreatedAt time.Time `json:"createdAt" gorm:"index;column:createdAt"`
	UpdatedAt time.Time `json:"updatedAt" gorm:"index;column:updatedAt"`
}
