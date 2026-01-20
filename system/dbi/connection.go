package dbi

import (
	"context"

	"github.com/Gofity/gofity/system/core"

	"github.com/Gofity/dbo"
	"github.com/Gofity/gokit"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type xInstance struct {
	core dbo.Instance
}

func (x *xInstance) Get(options ...dbo.O) (db *gorm.DB, err error) {
	return x.core.Get(options...)
}

func (x *xInstance) WithCancel(options ...dbo.O) (db *gorm.DB, cancel context.CancelFunc, err error) {
	return x.core.WithCancel(options...)
}

func (x *xInstance) migrate(models ...any) gokit.Runner {
	return func() (err error) {
		return x.core.Migrate(models...)
	}
}

func (x *xInstance) seed(seeders ...dbo.SeederEntry) gokit.Runner {
	return func() (err error) {
		return x.core.Seed(seeders...)
	}
}

// ====================

var DB xInstance

func Connect() gokit.Runner {
	return func() (err error) {
		config := &core.Config.Database

		connector := dbo.NewConnector(dbo.Options{
			Driver:          config.Driver,
			Host:            config.Host,
			Port:            config.Port,
			Username:        config.Username,
			Password:        config.Password,
			DBName:          config.Name,
			Charset:         config.Charset,
			Collation:       config.Collation,
			DSN:             config.DSN,
			Engine:          config.Engine,
			MaxOpenConns:    config.MaxOpenConns,
			MaxIdleConns:    config.MaxIdleConns,
			ConnMaxLifetime: config.ConnMaxLifetime,
			ConnMaxIdleTime: config.ConnMaxIdleTime,
			Config: &gorm.Config{
				NamingStrategy:  schema.NamingStrategy{SingularTable: true},
				Logger:          logger.Default.LogMode(logger.Silent),
				CreateBatchSize: config.CreateBatchSize,
			},
		})

		DB.core, err = connector.Connect()

		return
	}
}
