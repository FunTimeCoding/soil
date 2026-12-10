package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact_group"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ContactGroups(x context.Context) ([]*contact_group.Group, error) {
	result, _, e := c.client.TenancyAPI.TenancyContactGroupsList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return contact_group.NewSlice(result.Results), nil
}
