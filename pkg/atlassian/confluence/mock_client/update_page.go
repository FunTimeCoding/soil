package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) UpdatePage(
	_ context.Context,
	identifier string,
	title string,
	markdown string,
	message string,
) (*page.Page, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if f := c.failures.Caller(); f != nil {
		return nil, f
	}

	e, okay := c.pages[identifier]

	if !okay || e.Deleted || e.Page == nil {
		return nil, not_found.New(constant.ConfluencePageKind, identifier)
	}

	e.Page.Title = title
	e.Page.Body.Storage.Value = markdown
	e.Page.Version.Number++
	e.Page.Version.Message = message

	return importPage(e.Page), nil
}
