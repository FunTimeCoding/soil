package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (c *Client) AcquireTarget(_ string) (context.Context, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.started == nil {
		return nil, unavailable.Format(constant.ChromiumNotRunning)
	}

	return c.started, nil
}
