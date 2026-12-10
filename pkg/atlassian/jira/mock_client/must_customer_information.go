package mock_client

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCustomerInformation(x context.Context) *models.InfoScheme {
	result, e := c.CustomerInformation(x)
	errors.PanicOnError(e)

	return result
}
