package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/bookmark"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Bookmarks(x context.Context) ([]*bookmark.Bookmark, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Bookmark, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasBookmarksList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return bookmark.NewSlice(rows), nil
}
