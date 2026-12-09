package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/option"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustIssueOption(x context.Context) *option.Issue {
	result, e := c.IssueOption(x)
	errors.PanicOnError(e)

	return result
}
