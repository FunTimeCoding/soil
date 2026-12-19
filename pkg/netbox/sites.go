package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Sites(x context.Context) ([]*site.Site, error) {
	if len(c.cache.Sites) != 0 {
		return c.cache.Sites, nil
	}

	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Site, bool, error) {
			result, _, f := c.client.DcimAPI.DcimSitesList(x).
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

	c.cache.Sites = site.NewSlice(rows)

	return c.cache.Sites, nil
}
