package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/jellyfin/library"
)

func (c *Client) Libraries(context.Context) ([]*library.Library, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return c.libraries, nil
}
