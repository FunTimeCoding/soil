package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/cable"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Cables(x context.Context) ([]*cable.Cable, error) {
	result, _, e := c.client.DcimAPI.DcimCablesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return cable.NewSlice(result.Results), nil
}
