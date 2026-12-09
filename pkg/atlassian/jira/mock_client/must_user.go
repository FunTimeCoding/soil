package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustUser(x context.Context) *jira.User {
	result, e := c.User(x)
	errors.PanicOnError(e)

	return result
}
