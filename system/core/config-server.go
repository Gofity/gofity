package core

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/Gofity/gokit"
)

type xConfigServerOptions struct {
	DefaultPort gokit.String
}

type xConfigServer struct {
	Socket gokit.String `yaml:"socket"`
	Host   gokit.String `yaml:"host"`
	Port   gokit.String `yaml:"port"`

	network gokit.String
	address gokit.String
}

func (x *xConfigServer) Network() string {
	return string(x.network)
}

func (x *xConfigServer) Address() string {
	return string(x.address)
}

func (x *xConfigServer) parse(options ...xConfigServerOptions) (err error) {
	var opts xConfigServerOptions

	if len(options) > 0 {
		opts = options[0]
	}

	x.Socket = x.Socket.TrimSpace()
	x.Host = x.Host.TrimSpace()

	switch true {
	case x.Socket != "":
		x.network = "unix"
		x.address = gokit.Path.Expand(x.Socket)

		dir := filepath.Dir(string(x.address))

		if !gokit.Path.IsDir(dir) {
			os.MkdirAll(dir, 0775)
		}

		os.Remove(string(x.address))

		return

	case x.Host != "":
		x.network = "tcp"

		address := x.Host
		x.Port = x.Port.TrimSpace()

		if x.Port == "" {
			opts.DefaultPort = opts.DefaultPort.TrimSpace()

			if opts.DefaultPort != "" {
				x.Port = opts.DefaultPort
			}
		}

		if x.Port != "" {
			address += ":" + x.Port
		}

		x.address = gokit.String(address)

		return
	}

	err = errors.New("invalid server configuration.")

	return
}
