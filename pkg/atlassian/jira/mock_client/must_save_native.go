package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSaveNative(
	x context.Context,
	i *jira.Issue,
) *issue.Issue {
	result, e := c.SaveNative(x, i)
	errors.PanicOnError(e)

	return result
}
