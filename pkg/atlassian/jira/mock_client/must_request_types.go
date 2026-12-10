package mock_client

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustRequestTypes(
	x context.Context,
	desk int,
	group int,
) *models.ProjectRequestTypePageScheme {
	result, e := c.RequestTypes(x, desk, group)
	errors.PanicOnError(e)

	return result
}
