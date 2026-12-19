package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Site(
	_ context.Context,
	n string,
) (*site.Site, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return name_match.Exact(
		c.sites,
		n,
		func(v *site.Site) string { return v.Name },
		constant.SiteKind,
	)
}
