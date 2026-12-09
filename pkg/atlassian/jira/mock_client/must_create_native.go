package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCreateNative(
	x context.Context,
	i *jira.Issue,
) *issue.Issue {
	result, e := c.CreateNative(x, i)
	errors.PanicOnError(e)

	return result
}
