package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/user_group"
)

func (c *Client) UserGroups(x context.Context) ([]*user_group.Group, error) {
	result, _, e := c.client.UsersAPI.UsersGroupsList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return user_group.NewSlice(result.Results), nil
}
