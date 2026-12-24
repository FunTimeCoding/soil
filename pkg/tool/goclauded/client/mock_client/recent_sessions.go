package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/target"
)

func (c *Client) RecentSessions(
	x context.Context,
	limit int,
) ([]*target.Target, error) {
	if e := x.Err(); e != nil {
		return nil, e
	}

	c.mutex.Lock()

	if c.Failure != nil {
		c.mutex.Unlock()

		return nil, c.Failure
	}

	result := c.sessions[:min(limit, len(c.sessions))]
	hook := c.readHook
	c.mutex.Unlock()

	if hook != nil {
		hook()
	}

	return result, nil
}
