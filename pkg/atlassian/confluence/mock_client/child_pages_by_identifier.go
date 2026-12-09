package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
)

func (c *Client) ChildPagesByIdentifier(
	_ context.Context,
	identifier string,
) ([]*page.Page, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if f := c.failures.Caller(); f != nil {
		return nil, f
	}

	var result []*page.Page

	for _, e := range c.pages {
		if e.Deleted || e.Page == nil {
			continue
		}

		if e.Page.ParentIdentifier == identifier {
			result = append(result, toPage(e.Page))
		}
	}

	return result, nil
}
