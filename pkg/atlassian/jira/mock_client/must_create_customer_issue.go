package mock_client

import (
	"context"
	"github.com/ctreminiom/go-atlassian/v2/pkg/infra/models"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCreateCustomerIssue(
	x context.Context,
	desk int,
	requestType int,
	summary string,
	description string,
) *models.CustomerRequestScheme {
	result, e := c.CreateCustomerIssue(
		x,
		desk,
		requestType,
		summary,
		description,
	)
	errors.PanicOnError(e)

	return result
}
