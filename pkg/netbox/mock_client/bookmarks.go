package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
)

func (c *Client) Bookmarks(context.Context) ([]*bookmark.Bookmark, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return nil, nil
}
