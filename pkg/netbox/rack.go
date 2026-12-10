package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
)

func (c *Client) Rack(
	x context.Context,
	n string,
) (*rack.Rack, error) {
	result, e := c.RacksByName(x, n)

	if e != nil {
		return nil, e
	}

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
