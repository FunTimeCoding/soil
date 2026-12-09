package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func (c *Client) PagesBySpaceName(
	x context.Context,
	n string,
) ([]*page.Page, error) {
	s, e := c.Space(x, n)

	if e != nil {
		return nil, e
	}

	return c.SpacePages(x, s.Identifier, "")
}
