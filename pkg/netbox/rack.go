package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/name_match"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Rack(
	x context.Context,
	n string,
) (*rack.Rack, error) {
	listed, _, e := c.client.DcimAPI.DcimRacksList(x).
		Name([]string{n}).
		Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return name_match.Exact(
		rack.NewSlice(listed.Results),
		n,
		func(v *rack.Rack) string { return v.Name },
		constant.RackKind,
	)
}
