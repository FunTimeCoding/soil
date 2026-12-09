package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) Favorites(x context.Context) ([]*page.Page, error) {
	results, e := c.Search(x, "favorite=currentUser()")

	if e != nil {
		return nil, e
	}

	var result []*page.Page

	for _, r := range results {
		if r.Raw.Type == constant.ConfluencePageType {
			p, f := c.Page(x, r.Raw.Identifier)

			if f != nil {
				return nil, f
			}

			result = append(result, p)
		}
	}

	return result, nil
}
