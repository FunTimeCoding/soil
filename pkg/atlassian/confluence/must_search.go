package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/search_result"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) MustSearch(
	x context.Context,
	query string,
	a ...any,
) []*search_result.Result {
	result, e := c.Search(x, query, a...)
	errors.PanicOnError(e)

	return result
}
