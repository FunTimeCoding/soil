package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/service"
)

func (c *Client) Services(x context.Context) []service.Service {
	r, e := c.userClient.Service.List(x, &service.ListRequest{})
	errors.PanicOnError(e)

	return r.Services
}
