package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
)

func (c *Client) DraftPages(x context.Context) ([]*page.Page, error) {
	l := locator.New(c.host).Base(constant.ConfluenceOldBase).Path("/content").Set(
		"type",
		constant.ConfluencePageType,
	).Set(
		constant.ConfluenceStatus,
		constant.ConfluenceDraftStatus,
	).Set(
		constant.ConfluenceExpand,
		"body.storage,version",
	).String()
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

	return page.NewSlice(result, c.host), nil
}
