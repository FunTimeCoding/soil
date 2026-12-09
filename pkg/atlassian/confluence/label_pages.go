package confluence

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) LabelPages(
	x context.Context,
	labelIdentifier string,
) ([]*page.Page, error) {
	var result *response.Pages

	if e := c.basic.Get(
		x,
		c.basic.Base().Copy().Path(
			"%s/%s%s",
			constant.ConfluenceLabel,
			labelIdentifier,
			constant.ConfluencePage,
		).Set(
			constant.ConfluenceBodyFormat,
			constant.ConfluenceStorageFormat,
		).String(),
		&result,
	); e != nil {
		return nil, e
	}

	return page.NewSlice(result.Results, c.host), nil
}
