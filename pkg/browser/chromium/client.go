package chromium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"sync"
)

type Client struct {
	host            string
	port            int
	locator         string
	requester       *requester.Requester
	scope           *cancel_scope.Scope
	allocator       context.Context
	allocatorCancel context.CancelFunc
	context         context.Context
	cancel          context.CancelFunc
	targets         map[string]context.Context
	mutex           sync.Mutex
	connecting      sync.Mutex
	listening       bool
}
