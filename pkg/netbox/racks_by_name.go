package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/rack"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RacksByName(
	x context.Context,
	n string,
) ([]*rack.Rack, error) {
	result, _, e := c.client.DcimAPI.DcimRacksList(x).Name([]string{n}).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return rack.NewSlice(result.Results), nil
}
