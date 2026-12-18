package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/opsgenie/user"
	"github.com/funtimecoding/soil/pkg/errors"
	rawUser "github.com/opsgenie/opsgenie-go-sdk-v2/user"
)

func (c *Client) Users(x context.Context) []*user.User {
	result, e := c.userClient.User.List(x, &rawUser.ListRequest{})
	errors.PanicOnError(e)

	return user.NewSlice(result.Users)
}
