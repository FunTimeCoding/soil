package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustChildPages(
	x context.Context,
	parent string,
) []*page.Page {
	result, e := c.ChildPages(x, parent)
	errors.PanicOnError(e)

	return result
}
