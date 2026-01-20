package cli

import "github.com/Gofity/gokit"

type xConfig struct{}

func (x *xConfig) Run(args gokit.Array[string]) (err error) {
	return
}

var Config xConfig
