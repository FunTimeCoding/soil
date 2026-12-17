package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Rack(
	x context.Context,
	n string,
) (*rack.Rack, error) {
	listed, _, e := c.client.DcimAPI.DcimRacksList(x).Name([]string{n}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	result := rack.NewSlice(listed.Results)

	if len(result) == 0 {
		return nil, not_found.New(constant.RackKind, n)
	}

	if len(result) > 1 {
		return nil, ambiguous.Format(
			"expected 1 rack named %s, got %d",
			n,
			len(result),
		)
	}

	return result[0], nil
}
