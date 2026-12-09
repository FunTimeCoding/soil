package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustTransitions(
	x context.Context,
	key string,
) []jira.Transition {
	result, e := c.Transitions(x, key)
	errors.PanicOnError(e)

	return result
}
