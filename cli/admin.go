package cli

import "github.com/Gofity/gokit"

type xAdmin struct{}

func (x *xAdmin) Run(args gokit.Array[string]) (err error) {
	return
}

var Admin xAdmin
