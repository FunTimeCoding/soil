package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) SpacePages(
	x context.Context,
	identifier string,
	status string,
) ([]*page.Page, error) {
	if status == "" {
		status = constant.ConfluenceCurrentStatus
	}

	if status == constant.ConfluenceDraftStatus {
		return c.spaceDraftPages(x)
	}

	l := c.basic.Base().Copy().Path(
		"%s/%s%s",
		constant.ConfluenceSpace,
		identifier,
		constant.ConfluencePage,
	).Set(
		constant.ConfluenceBodyFormat,
		constant.ConfluenceStorageFormat,
	).Set(constant.ConfluenceStatus, status).String()
	var result []*response.Page

	for {
		var s *response.Pages

		if e := c.basic.Get(x, l, &s); e != nil {
			return nil, e
		}

		result = append(result, s.Results...)

		if s.Links.Next == "" {
			break
		}

		l = c.basic.Next(s.Links.Next)
	}

	return page.Sort(page.NewSlice(result, c.host)), nil
}
