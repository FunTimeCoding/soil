package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) DraftOverlay(
	_ context.Context,
	identifier string,
) (*page.Page, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if f := c.failures.Caller(); f != nil {
		return nil, f
	}

	e, okay := c.pages[identifier]

	if !okay || e.Deleted {
		return nil, not_found.New(constant.ConfluencePageKind, identifier)
	}

	if e.Draft != nil {
		return importPage(e.Draft), nil
	}

	if e.Page != nil {
		return importPage(e.Page), nil
	}

	return nil, not_found.New(constant.ConfluencePageKind, identifier)
}
