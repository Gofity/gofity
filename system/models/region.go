package models

import (
	"github.com/Gofity/dbo"
	"gorm.io/gorm"
)

type Region struct {
	RowID

	CountryCode      string            `json:"countryCode" gorm:"index;column:countryCode;size:2;not null"`
	Country          *Country          `json:"country" gorm:"foreignKey:CountryCode;references:Code;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	StateID          uint64            `json:"stateId" gorm:"index;column:stateId;not null"`
	State            *State            `json:"state" gorm:"foreignKey:StateID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CommonName       string            `json:"commonName" gorm:"index;column:commonName;size:100;not null"`
	OfficialName     string            `json:"officialName" gorm:"index;column:officialName;size:100;not null"`
	Code             string            `json:"code" gorm:"index;column:code;size:100;not null"`
	Latitude         dbo.Null[float64] `json:"latitude" gorm:"index;column:latitude;type:float"`
	Longitude        dbo.Null[float64] `json:"longitude" gorm:"index;column:longitude;type:float"`
	IsActive         bool              `json:"isActive" gorm:"index;column:isActive;not null"`
	DisabledShipping bool              `json:"disabledShipping" gorm:"index;column:disabledShipping;not null"`
	DisablePOD       bool              `json:"disablePod" gorm:"index;column:disablePod;not null"`

	SoftDelete
	Timestamps
}

func (x *Region) PreloadCountry(db *gorm.DB) *gorm.DB {
	return db
}

func (x *Region) PreloadState(db *gorm.DB) *gorm.DB {
	return db
}
