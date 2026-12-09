package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChildPages(
	x context.Context,
	space string,
	name string,
) []*page.Page {
	result, e := c.ChildPages(x, space, name)
	errors.PanicOnError(e)

	return result
}
