package assistant

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/message"
)

func (c *Client) dispatch(
	x context.Context,
	m *message.Message,
) {
	c.recovery.Run(func() { c.deliver(x, m) })
}
