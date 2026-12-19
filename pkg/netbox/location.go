package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/location"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Location(
	x context.Context,
	n string,
) (*location.Location, error) {
	listed, _, e := c.client.DcimAPI.DcimLocationsList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		location.NewSlice(listed.Results),
		n,
		func(v *location.Location) string { return v.Name },
		constant.LocationKind,
	)
}
