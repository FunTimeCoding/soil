package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
)

func (c *Client) PostTrigger(
	x context.Context,
	v *change.Change,
) error {
	if e := x.Err(); e != nil {
		return e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.calls++

	if e := c.failures.Caller(); e != nil {
		return e
	}

	c.triggered = append(c.triggered, v)

	return nil
}
