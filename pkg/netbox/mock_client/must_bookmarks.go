package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
)

func (c *Client) MustBookmarks(x context.Context) []*bookmark.Bookmark {
	result, e := c.Bookmarks(x)
	errors.PanicOnError(e)

	return result
}
