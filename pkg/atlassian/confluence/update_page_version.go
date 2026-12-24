package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) UpdatePageVersion(
	x context.Context,
	identifier string,
	title string,
	markdown string,
	version int,
	message string,
) (*page.Page, error) {
	return c.PutPage(
		x,
		identifier,
		title,
		page.Storage(markdown),
		version,
		message,
		constant.ConfluenceCurrentStatus,
	)
}
