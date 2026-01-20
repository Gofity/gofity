package models

import "github.com/Gofity/dbo"

type Currency struct {
	RowID

	Name     string           `json:"name" gorm:"index;column:name;size:200;not null"`
	Code     string           `json:"code" gorm:"uniqueIndex;column:code;size:3;not null"`
	Symbol   dbo.Null[string] `json:"symbol" gorm:"index;column:symbol;size:50"`
	Position string           `json:"position" gorm:"index;column:position;size:10;not null;default:left"`
	IsActive bool             `json:"isActive" gorm:"index;column:isActive;not null"`

	SoftDelete
	Timestamps
}
