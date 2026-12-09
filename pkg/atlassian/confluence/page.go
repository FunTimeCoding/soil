package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func (c *Client) Page(
	x context.Context,
	identifier string,
) (*page.Page, error) {
	return c.pageWithStatus(x, identifier, "")
}
