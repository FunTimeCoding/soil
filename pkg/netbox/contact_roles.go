package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/contact_role"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ContactRoles(x context.Context) ([]*contact_role.Role, error) {
	result, _, e := c.client.TenancyAPI.TenancyContactRolesList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return contact_role.NewSlice(result.Results), nil
}
