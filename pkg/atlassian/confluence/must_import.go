package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustImport(
	x context.Context,
	space string,
	parent string,
	base string,
	name string,
) *page.Page {
	result, e := c.Import(x, space, parent, base, name)
	errors.PanicOnError(e)

	return result
}
