package addons

import (
	"fmt"
	"net"
	"time"

	"github.com/Gofity/gofity/system/core"

	"github.com/Gofity/gokit/graceful"

	"github.com/fatih/color"
)

type xServer struct {
	reg xRegistry
}

func (x *xServer) runClient(conn net.Conn) (err error) {
	return graceful.Run(func(grace graceful.Grace) (err error) {
		client := x.reg.NewClient(conn)

		defer client.Remove()

		err = client.handshake()

		if err != nil {
			return
		}

		var input string

		for {
			select {
			case <-grace.Done():
				return

			default:
				input, err = client.ReadString('\n')

				if err != nil {
					return
				}

				go client.ParseInput(input)
			}
		}
	})
}

func (x *xServer) connect() (err error) {
	config := &core.Config.Addons
	network, address := config.Network(), config.Address()

	listener, err := net.Listen(network, address)

	if err != nil {
		return
	}

	defer listener.Close()

	addr := color.New(color.FgGreen).Sprint(listener.Addr())
	fmt.Println("\u2192 Addons listening on ", addr)

	var conn net.Conn

	for {
		conn, err = listener.Accept()

		if err != nil {
			break
		}

		go x.runClient(conn)
	}

	return
}

func (x *xServer) Start() (err error) {
	for {
		err = x.connect()

		if err == nil {
			break
		}

		time.Sleep(time.Second)
	}

	return
}

// ===================

func (x *xServer) init() {
	x.reg.init()
}

// ===================

var server xServer

func init() {
	server.init()
}
