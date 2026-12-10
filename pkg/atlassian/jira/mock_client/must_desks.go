package mock_client

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustDesks(x context.Context) *models.ServiceDeskPageScheme {
	result, e := c.Desks(x)
	errors.PanicOnError(e)

	return result
}
