package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) MustLatestEvent(
	x context.Context,
	organization string,
	issueIdentifier string,
) *response.Event {
	result, e := c.LatestEvent(x, organization, issueIdentifier)
	errors.PanicOnError(e)

	return result
}
