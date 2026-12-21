package connection

import (
	"context"
	"fmt"
	"github.com/coder/websocket/wsjson"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
)

func (c *Connection) send(
	x context.Context,
	o command,
	s Subscriber,
) error {
	c.Lock()
	defer c.Unlock()

	if c.connection == nil {
		return unreachable.Format("connection not open")
	}

	c.lastIdentifier++
	o.SetIdentifier(c.lastIdentifier)

	if s != nil {
		c.subscribers[c.lastIdentifier] = s
	}

	if e := wsjson.Write(x, c.connection, o); e != nil {
		delete(c.subscribers, c.lastIdentifier)

		return fmt.Errorf("send: %w", e)
	}

	return nil
}
