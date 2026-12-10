package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/custom_link"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) CustomLinks(x context.Context) ([]*custom_link.Link, error) {
	result, _, e := c.client.ExtrasAPI.ExtrasCustomLinksList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return custom_link.NewSlice(result.Results), nil
}
