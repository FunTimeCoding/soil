package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSpacePage(
	x context.Context,
	spaceName string,
	name string,
) *page.Page {
	result, e := c.SpacePage(x, spaceName, name)
	errors.PanicOnError(e)

	return result
}
