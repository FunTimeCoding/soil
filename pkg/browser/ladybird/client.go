package ladybird

import (
	"context"
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/ladybird_option"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/lifecycle/cancel_scope"
	"github.com/funtimecoding/soil/pkg/system/run/process"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
	"sync"
	"sync/atomic"
)

type Client struct {
	option     *ladybird_option.Option
	pool       *pool.Pool
	driver     *process.Process
	address    string
	session    string
	connection *websocket.Conn
	lost       chan struct{}
	mutex      sync.Mutex
	pending    map[int]chan *message.Reply
	identifier atomic.Int64
	scope      *cancel_scope.Scope
	started    context.Context
}
