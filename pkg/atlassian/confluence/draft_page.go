package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) DraftPage(
	x context.Context,
	identifier string,
) (*page.Page, error) {
	return c.pageWithStatus(x, identifier, constant.ConfluenceDraftStatus)
}
