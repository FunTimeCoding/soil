package connection

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assistant/connection/ping_command"
	"github.com/funtimecoding/soil/pkg/assistant/constant"
)

func (c *Connection) Ping(x context.Context) error {
	p := ping_command.New()
	p.Type = constant.Ping

	return c.send(x, p, nil)
}
