package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/space"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSpace(
	x context.Context,
	name string,
) *space.Space {
	result, e := c.Space(x, name)
	errors.PanicOnError(e)

	return result
}
