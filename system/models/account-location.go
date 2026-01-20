package models

import (
	"github.com/Gofity/dbo"

	"gorm.io/gorm"
)

type AccountLocation struct {
	RowID

	AccountID        uint64            `json:"accountId" gorm:"index;column:accountId;not null"`
	Account          *Account          `json:"account" gorm:"foreignKey:AccountID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	CountryCode      string            `json:"countryCode" gorm:"index;column:countryCode;size:5;not null"`
	Country          *Country          `json:"country" gorm:"foreignKey:CountryCode;references:Code;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	StateID          uint64            `json:"stateId" gorm:"index;column:stateId;not null"`
	State            *State            `json:"state" gorm:"foreignKey:StateID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	RegionID         uint64            `json:"regionId" gorm:"index;column:regionId;not null"`
	Region           *Region           `json:"region" gorm:"foreignKey:RegionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Address1         string            `json:"address1" gorm:"index;column:address1;not null;size:200"`
	Address2         string            `json:"address2" gorm:"index;column:address2;size:200"`
	Landmark         dbo.Null[string]  `json:"landmark" gorm:"index;column:landmark;size:100"`
	Description      dbo.Null[string]  `json:"description" gorm:"column:description;size:500"`
	ZipPostal        string            `json:"zipPostal" gorm:"index;column:zipPostal;size:50"`
	Latitude         dbo.Null[float64] `json:"latitude" gorm:"index;column:latitude;type:float"`
	Longitude        dbo.Null[float64] `json:"longitude" gorm:"index;column:longitude;type:float"`
	VerificationCode string            `json:"-" gorm:"index;column:verificationCode;size:150"`
	IsVerified       bool              `json:"isVerified" gorm:"index;column:isVerified;not null;default:false"`
	IsVisible        bool              `json:"-" gorm:"index;column:isVisible;not null;default:false"`

	Timestamps
}

func (x *AccountLocation) PreloadCountry(db *gorm.DB) *gorm.DB {
	return db
}

func (x *AccountLocation) PreloadState(db *gorm.DB) *gorm.DB {
	return db
}

func (x *AccountLocation) PreloadRegion(db *gorm.DB) *gorm.DB {
	return db
}
