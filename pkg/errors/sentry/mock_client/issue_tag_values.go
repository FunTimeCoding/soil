package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
)

func (c *Client) IssueTagValues(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ int,
) ([]response.TagValue, error) {
	return nil, c.Failure
}
