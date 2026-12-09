package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPagesBySpaceName(
	x context.Context,
	n string,
) []*page.Page {
	result, e := c.PagesBySpaceName(x, n)
	errors.PanicOnError(e)

	return result
}
