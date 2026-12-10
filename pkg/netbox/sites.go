package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Sites(x context.Context) ([]*site.Site, error) {
	if len(c.cache.Sites) != 0 {
		return c.cache.Sites, nil
	}

	result, _, e := c.client.DcimAPI.DcimSitesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Sites = site.NewSlice(result.Results)

	return c.cache.Sites, nil
}
