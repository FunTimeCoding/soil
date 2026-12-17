package kestra

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/kestra-io/client-sdk/go-sdk/v2/kestra_api_client"
)

func (c *Client) Users(x context.Context) []kestra_api_client.IAMUserControllerApiUserSummary {
	result, r, e := c.client.UsersAPI.ListUsers(x).Page(0).Size(10).Execute()
	errors.PanicOnWebError(r, e)

	return result.Results
}
