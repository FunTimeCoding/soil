package ladybird

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Close() {
	c.scope.Cancel()
	c.mutex.Lock()
	connection := c.connection
	session := c.session
	started := c.started
	c.session = ""
	c.connection = nil
	c.mutex.Unlock()
	defer c.pool.Close()
	defer c.stopDriver()

	if connection != nil {
		errors.Log(connection.CloseNow())
	}

	if session != "" {
		errors.Log(c.endSession(context.WithoutCancel(started), session))
	}
}
