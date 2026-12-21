package ladybird

import (
	"context"
	"github.com/coder/websocket"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Start(x context.Context) {
	y := c.scope.Open(x)
	c.mutex.Lock()
	c.started = x
	c.mutex.Unlock()

	if c.address == "" {
		c.launch(x)
		defer c.rollbackLaunch()
	}

	c.waitDriver(y)
	s := c.createSession(y)
	connection, _, e := websocket.Dial(
		y,
		s.Value.Capabilities.WebSocket,
		&websocket.DialOptions{HTTPClient: c.pool.ExchangeClient()},
	)
	errors.Panic(e)
	connection.SetReadLimit(constant.LadybirdReadLimit)
	c.mutex.Lock()
	c.session = s.Value.SessionIdentifier
	c.connection = connection
	c.lost = make(chan struct{})
	lost := c.lost
	c.mutex.Unlock()
	go c.readLoop(y, connection, lost)
	c.prepare(y)
}
