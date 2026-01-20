package addons

import (
	"bufio"
	"net"
	"sync"

	"github.com/google/uuid"
)

type xRegistry struct {
	mutex   sync.Mutex
	clients map[string]*xClient
}

func (x *xRegistry) NewClient(conn net.Conn) (client *xClient) {
	x.mutex.Lock()

	defer x.mutex.Unlock()

	id := uuid.NewString()

	defer func() {
		x.clients[id] = client
	}()

	return &xClient{
		Conn:   conn,
		Reader: bufio.NewReader(conn),
		id:     id,
		reg:    x,
	}
}

func (x *xRegistry) remove(id string) {
	x.mutex.Lock()

	defer x.mutex.Unlock()

	delete(x.clients, id)
}

// =======================

func (x *xRegistry) init() {
	if x.clients == nil {
		x.clients = map[string]*xClient{}
	}
}
