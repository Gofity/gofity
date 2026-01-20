package addons

import "github.com/Gofity/gokit"

func Run() gokit.Runner {
	return func() (err error) {
		go server.Start()
		return
	}
}
