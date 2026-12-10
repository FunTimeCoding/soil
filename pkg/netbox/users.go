package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/user"
)

func (c *Client) Users(x context.Context) ([]*user.User, error) {
	result, _, e := c.client.UsersAPI.UsersUsersList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return user.NewSlice(result.Results), nil
}
