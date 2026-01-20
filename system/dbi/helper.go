package dbi

import (
	"github.com/Gofity/gofity/system/models"
	"github.com/Gofity/gofity/system/seeders"

	"github.com/Gofity/gokit"
)

type xHelper struct{}

func (x *xHelper) Migrate() gokit.Runner {
	return DB.migrate(
		&models.Continent{},
		&models.Currency{},
		&models.Country{},
		&models.State{},
		&models.Region{},
		&models.Timezone{},

		&models.Account{},
		&models.AccountDob{},
		&models.AccountAuth{},
		&models.AccountLocation{},
		&models.AccountSession{},
		&models.AccountRecovery{},
		&models.AccountConfig{},

		&models.Config{},
	)
}

func (x *xHelper) Seed() gokit.Runner {
	return DB.seed(
		&seeders.Country{},
	)
}

var Helper xHelper
