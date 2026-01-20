package core

import "github.com/Gofity/gokit"

type xConfigAddons struct {
	xConfigServer `yaml:",inline"`
}

func (x *xConfigAddons) sanitize() gokit.Runner {
	return func() (err error) {
		err = x.parse(xConfigServerOptions{
			DefaultPort: "8000",
		})

		return
	}
}
