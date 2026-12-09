package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSpacePages(
	x context.Context,
	identifier string,
) []*page.Page {
	result, e := c.SpacePages(x, identifier, "")
	errors.PanicOnError(e)

	return result
}
