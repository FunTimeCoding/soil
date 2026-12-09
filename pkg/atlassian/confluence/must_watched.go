package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustWatched(x context.Context) []*page.Page {
	result, e := c.Watched(x)
	errors.PanicOnError(e)

	return result
}
