package seeders

import (
	"github.com/Gofity/dbo"

	"gorm.io/gorm"
)

type Country struct {
	dbo.SeederEntry
}

func (x Country) Name() string {
	return "Countries"
}

func (x Country) Handler(db *gorm.DB) (err error) {
	return
}
