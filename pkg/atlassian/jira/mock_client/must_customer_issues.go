package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/issue/customer"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustCustomerIssues(
	x context.Context,
	all bool,
) []*customer.Issue {
	result, e := c.CustomerIssues(x, all)
	errors.PanicOnError(e)

	return result
}
