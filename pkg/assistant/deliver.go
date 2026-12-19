package assistant

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/message"
	"github.com/funtimecoding/soil/pkg/errors/sentry/recovery"
)

func (c *Client) deliver(
	x context.Context,
	m *message.Message,
) {
	if v := recovery.Catch(func() { c.subscriber(x, m) }); v != nil {
		panic(withEventContext(m, v))
	}
}
