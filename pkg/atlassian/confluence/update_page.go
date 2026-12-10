package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func (c *Client) UpdatePage(
	x context.Context,
	identifier string,
	title string,
	markdown string,
	message string,
) (*page.Page, error) {
	current, e := c.Page(x, identifier)

	if e != nil {
		return nil, e
	}

	return c.UpdatePageVersion(
		x,
		identifier,
		title,
		markdown,
		current.Raw.Version.Number+1,
		message,
	)
}
