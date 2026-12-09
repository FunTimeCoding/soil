package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func (c *Client) spaceDraftPages(x context.Context) ([]*page.Page, error) {
	return c.DraftPages(x)
}
