package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustPages(x context.Context) []*page.Page {
	result, e := c.Pages(x)
	errors.PanicOnError(e)

	return result
}
