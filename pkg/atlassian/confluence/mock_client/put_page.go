package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
)

func (c *Client) PutPage(
	_ context.Context,
	identifier string,
	title string,
	body string,
	version int,
	message string,
	status string,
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

	if status == constant.ConfluenceDraftStatus {
		if e.Page == nil {
			return nil, not_found.New(constant.ConfluencePageKind, identifier)
		}

		draft := *e.Page
		draft.Title = title
		draft.Body.Storage.Value = body
		draft.Version.Number = version
		draft.Version.Message = message
		draft.Status = constant.ConfluenceDraftStatus
		e.Draft = &draft

		return importPage(e.Draft), nil
	}

	if e.Page == nil {
		return nil, not_found.New(constant.ConfluencePageKind, identifier)
	}

	e.Page.Title = title
	e.Page.Body.Storage.Value = body
	e.Page.Version.Number = version
	e.Page.Version.Message = message
	e.Page.Status = constant.ConfluenceCurrentStatus
	e.Draft = nil

	return importPage(e.Page), nil
}
