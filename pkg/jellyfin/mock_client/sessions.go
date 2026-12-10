package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/session"
)

func (c *Client) Sessions(context.Context) ([]*session.Session, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.sessions, nil
}
