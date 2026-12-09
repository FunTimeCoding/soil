package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSpaces(x context.Context) []*space.Space {
	result, e := c.Spaces(x)
	errors.PanicOnError(e)

	return result
}
