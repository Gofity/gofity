package addons

import (
	"context"
	"sync"
)

type xAddonContext = context.Context

type Context struct {
	xAddonContext

	mutex sync.Mutex
}
