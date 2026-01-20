package app

import (
	"net"
	"net/http"
	"os"

	"github.com/Gofity/gofity/system/core"

	"github.com/Gofity/gokit"
	"github.com/labstack/echo/v4"
)

func Run() gokit.Runner {
	return func() (err error) {
		config := &core.Config

		network, address := config.Network(), config.Address()
		listener, err := net.Listen(network, address)

		if err != nil {
			return
		}

		srv := echo.New()
		srv.Listener = listener

		if network == "unix" {
			defer listener.Close()

			err = os.Chmod(address, 0775)

			if err != nil {
				return
			}
		}

		server := &http.Server{}

		return srv.StartServer(server)
	}
}
