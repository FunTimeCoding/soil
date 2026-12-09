package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustFavorites(x context.Context) []*page.Page {
	result, e := c.Favorites(x)
	errors.PanicOnError(e)

	return result
}
