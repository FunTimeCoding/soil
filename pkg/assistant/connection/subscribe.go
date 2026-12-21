package connection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/connection/subscribe_command"
	"github.com/funtimecoding/soil/pkg/assistant/constant"
)

func (c *Connection) Subscribe(
	x context.Context,
	event string,
	s Subscriber,
) error {
	o := subscribe_command.New()
	o.Type = constant.Subscribe
	o.Event = event

	return c.send(x, o, s)
}
