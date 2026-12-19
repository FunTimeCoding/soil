package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/nextcloud/usage"
)

func (c *Client) Fetch(x context.Context) (*usage.Usage, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.Failure != nil {
		return nil, c.Failure
	}

	return usage.New(c.usage.Files, c.usage.Shares), nil
}
