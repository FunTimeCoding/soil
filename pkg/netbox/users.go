package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/user"
)

func (c *Client) Users(x context.Context) ([]*user.User, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.User, bool, error) {
			result, _, f := c.client.UsersAPI.UsersUsersList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return user.NewSlice(rows), nil
}
