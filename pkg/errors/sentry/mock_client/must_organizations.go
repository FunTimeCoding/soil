package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustOrganizations(x context.Context) []response.Organization {
	result, e := c.Organizations(x)
	errors.PanicOnError(e)

	return result
}
