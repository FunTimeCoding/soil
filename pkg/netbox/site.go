package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Site(
	x context.Context,
	n string,
) (*site.Site, error) {
	listed, _, e := c.client.DcimAPI.DcimSitesList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		site.NewSlice(listed.Results),
		n,
		func(v *site.Site) string { return v.Name },
		constant.SiteKind,
	)
}
