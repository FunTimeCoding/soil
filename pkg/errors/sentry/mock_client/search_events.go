package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"github.com/funtimecoding/soil/pkg/errors/sentry/page"
)

func (c *Client) SearchEvents(
	_ context.Context,
	_ string,
	_ string,
	project string,
	_ int,
	_ string,
) (*page.Page[response.EventRow], error) {
	c.eventSearchProject = project

	if c.Failure != nil {
		return nil, c.Failure
	}

	return &page.Page[response.EventRow]{}, nil
}
