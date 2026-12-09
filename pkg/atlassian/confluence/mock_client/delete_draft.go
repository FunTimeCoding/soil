package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) DeleteDraft(
	_ context.Context,
	pageIdentifier string,
) error {
	if c.Failure != nil {
		return c.Failure
	}

	if f := c.failures.Caller(); f != nil {
		return f
	}

	e, okay := c.pages[pageIdentifier]

	if !okay || e.Deleted {
		return not_found.New(constant.ConfluencePageKind, pageIdentifier)
	}

	if e.Page != nil && e.Page.Status == "draft" {
		e.Deleted = true

		return nil
	}

	return not_found.New(constant.ConfluencePageKind, pageIdentifier)
}
