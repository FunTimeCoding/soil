package connection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/message"
)

func (c *Connection) consumeEvent(
	x context.Context,
	m *message.Message,
) {
	c.RLock()
	f, okay := c.subscribers[m.Identifier]
	c.RUnlock()

	if !okay {
		return
	}

	go f(x, m)
}
