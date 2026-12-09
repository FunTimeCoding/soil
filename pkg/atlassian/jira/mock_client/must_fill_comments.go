package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustFillComments(
	x context.Context,
	v []*issue.Issue,
) {
	errors.PanicOnError(c.FillComments(x, v))
}
