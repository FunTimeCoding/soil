package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/account"
)

func (c *Client) Account(x context.Context) *account.GetResult {
	result, e := c.userClient.Account.Get(x, &account.GetRequest{})
	errors.PanicOnError(e)

	return result
}
