package mock_client

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSetField(
	x context.Context,
	i *jira.Issue,
	name string,
	value any,
) {
	errors.PanicOnError(c.SetField(x, i, name, value))
}
