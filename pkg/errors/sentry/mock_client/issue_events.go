package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
)

func (c *Client) IssueEvents(
	_ context.Context,
	_ string,
	_ string,
	_ string,
	_ int,
	_ string,
) (*page.Page[response.Event], error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[response.Event]{}, nil
}
