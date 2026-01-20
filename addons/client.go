package addons

import (
	"bufio"
	"net"
	"sync"
)

type xClient struct {
	net.Conn

	*bufio.Reader

	mutex sync.Mutex
	reg   *xRegistry
	id    string
}

func (x *xClient) Remove() {
	if x.reg == nil {
		return
	}

	x.reg.remove(x.id)
}

func (x *xClient) handshake() (err error) {
	return
}

func (x *xClient) ParseInput(input string) (err error) {
	return
}
