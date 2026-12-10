package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/rack_role"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) RackRoles(x context.Context) ([]*rack_role.Role, error) {
	result, _, e := c.client.DcimAPI.DcimRackRolesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return rack_role.NewSlice(result.Results), nil
}
