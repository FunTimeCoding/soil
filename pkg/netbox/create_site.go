package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) CreateSite(
	x context.Context,
	name string,
) (*site.Site, error) {
	q := netbox.NewWritableSiteRequest(name, slug(name))
	result, _, e := c.client.DcimAPI.DcimSitesCreate(x).WritableSiteRequest(
		*q,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	c.cache.Sites = nil

	return site.New(result), nil
}
