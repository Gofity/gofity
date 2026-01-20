package models

import "gorm.io/gorm"

type Continent struct {
	RowID

	GeonameID uint64 `json:"geonameId" gorm:"-"`
	Code      string `json:"code" gorm:"uniqueIndex;column:code;size:2;not null"`
	Name      string `json:"name" gorm:"index;column:name;size:100;not null"`

	SoftDelete
	Timestamps
}

func (x *Continent) BeforeSave(db *gorm.DB) (err error) {
	if x.ID > 0 {
		return
	}

	if x.GeonameID > 0 {
		x.ID = x.GeonameID
	}

	return
}
