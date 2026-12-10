package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) Services(x context.Context) ([]*service.Service, error) {
	result, _, e := c.client.IpamAPI.IpamServicesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service.NewSlice(result.Results), nil
}
