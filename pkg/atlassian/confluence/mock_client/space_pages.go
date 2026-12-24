package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) SpacePages(
	_ context.Context,
	identifier string,
	status string,
) ([]*page.Page, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	if f := c.failures.Caller(); f != nil {
		return nil, f
	}

	if status == "" {
		status = constant.ConfluenceCurrentStatus
	}

	var result []*page.Page

	for _, e := range c.pages {
		if e.Deleted || e.Page == nil {
			continue
		}

		if e.Page.SpaceIdentifier != identifier {
			continue
		}

		if e.Page.Status != status {
			continue
		}

		result = append(result, importPage(e.Page))
	}

	return result, nil
}
