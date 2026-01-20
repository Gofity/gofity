package models

import (
	"github.com/Gofity/dbo"

	"gorm.io/gorm"
)

type Country struct {
	RowID

	CommonName     string            `json:"commonName" gorm:"index;column:commonName;size:100;not null"`
	OfficialName   string            `json:"officialName" gorm:"index;column:officialName;size:100;not null"`
	Capital        dbo.Set[string]   `json:"capital" gorm:"index;column:capital;not null"`
	Code           string            `json:"code" gorm:"uniqueIndex;column:code;size:2;not null"`
	Code3          string            `json:"code3" gorm:"uniqueIndex;column:code3;size:3;not null"`
	Region         string            `json:"region" gorm:"index;column:region;size:2;not null"`
	Continent      *Continent        `json:"continent" gorm:"foreignKey:Region;references:Code;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	Subregion      string            `json:"subregion" gorm:"index;column:subregion;size:100;not null"`
	Timezones      []*Timezone       `json:"timezones" gorm:"foreignKey:CountryCode;references:Code"`
	Currencies     []*Currency       `json:"currencies" gorm:"many2many:country_currency"`
	TLD            dbo.Set[string]   `json:"tld" gorm:"index;column:tld;not null"`
	PhoneCodes     dbo.Set[string]   `json:"phoneCodes" gorm:"index;column:phoneCodes;size:2000;not null"`
	LandlineLength int               `json:"landlineLength" gorm:"index;column:landlineLength;not null;default:8"`
	MobileLength   int               `json:"mobileLength" gorm:"index;column:mobileLength;not null;default:10"`
	Latitude       dbo.Null[float64] `json:"latitude" gorm:"index;column:latitude;type:float"`
	Longitude      dbo.Null[float64] `json:"longitude" gorm:"index;column:longitude;type:float"`
	IsActive       bool              `json:"isActive" gorm:"index;column:isActive;not null"`

	SoftDelete
	Timestamps
}

func (x *Country) PreloadContinent(db *gorm.DB) *gorm.DB {
	return db
}

func (x *Country) PreloadTimezones(db *gorm.DB) *gorm.DB {
	return db
}
