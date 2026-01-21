package cli

import (
	"github.com/Gofity/gofity/system/core"
	"github.com/Gofity/gofity/system/dbi"
	"github.com/Gofity/gokit"
)

type xAdmin struct{}

func (x *xAdmin) Run(args gokit.Array[string]) (err error) {
	return gokit.Run(
		core.Config.Load(),

		dbi.Connect(),
		dbi.Helper.Migrate(),
		dbi.Helper.Seed(),
	)
}

var Admin xAdmin
