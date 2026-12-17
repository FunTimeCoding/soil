package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/site"
)

func (c *Client) Site(
	x context.Context,
	n string,
) (*site.Site, error) {
	listed, _, e := c.client.DcimAPI.DcimSitesList(x).Name([]string{n}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	result := site.NewSlice(listed.Results)

	if len(result) == 0 {
		return nil, not_found.New(constant.SiteKind, n)
	}

	if len(result) > 1 {
		return nil, ambiguous.Format(
			"expected 1 site named %s, got %d",
			n,
			len(result),
		)
	}

	return result[0], nil
}
