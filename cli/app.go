package cli

import (
	"github.com/Gofity/gofity/addons"
	"github.com/Gofity/gofity/app"
	"github.com/Gofity/gofity/system/core"
	"github.com/Gofity/gofity/system/dbi"
	"github.com/Gofity/gokit"
)

type xApp struct{}

func (x *xApp) Run(args gokit.Array[string]) (err error) {
	return gokit.Run(
		core.Config.Load(),

		dbi.Connect(),
		dbi.Helper.Migrate(),
		dbi.Helper.Seed(),

		addons.Run(),
		app.Run(),
	)
}

var App xApp
