package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) SitesByName(
	x context.Context,
	n string,
) ([]*site.Site, error) {
	result, _, e := c.client.DcimAPI.DcimSitesList(x).Name([]string{n}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return site.NewSlice(result.Results), nil
}
