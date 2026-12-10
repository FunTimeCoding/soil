package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/system_number"
)

func (c *Client) SystemNumbers(x context.Context) ([]*system_number.Number, error) {
	result, _, e := c.client.IpamAPI.IpamAsnsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return system_number.NewSlice(result.Results), nil
}
