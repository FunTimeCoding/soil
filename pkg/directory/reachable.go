package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) Reachable(x context.Context) error {
	connection, e := c.connect(x)

	if e != nil {
		return e
	}

	errors.LogClose(connection)

	return nil
}
