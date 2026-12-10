package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Bookmarks(x context.Context) ([]*bookmark.Bookmark, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasBookmarksList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return bookmark.NewSlice(result.Results), nil
}
