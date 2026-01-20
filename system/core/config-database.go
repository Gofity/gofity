package core

import (
	"github.com/Gofity/dbo"
	"github.com/Gofity/gokit"
)

type xConfigDatabase struct {
	Driver          dbo.DRIVER `yaml:"driver"`
	Host            string     `yaml:"host"`
	Port            string     `yaml:"port"`
	Name            string     `yaml:"name"`
	Username        string     `yaml:"username"`
	Password        string     `yaml:"password"`
	Charset         string     `yaml:"charset"`
	Collation       string     `yaml:"collation"`
	DSN             string     `yaml:"dsn"`
	Engine          dbo.ENGINE `yaml:"engine"`
	CreateBatchSize int        `yaml:"create_batch_size"`
	MaxOpenConns    int        `yaml:"max_open_conns"`
	MaxIdleConns    int        `yaml:"max_idle_conns"`
	ConnMaxLifetime int        `yaml:"conn_max_lifetime"`
	ConnMaxIdleTime int        `yaml:"conn_max_idle_time"`
}

func (x *xConfigDatabase) sanitize() gokit.Runner {
	return func() (err error) {
		return
	}
}
