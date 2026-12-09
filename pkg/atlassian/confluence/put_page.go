package confluence

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/basic/response"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence/page/page_put"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
)

func (c *Client) PutPage(
	x context.Context,
	identifier string,
	title string,
	body string,
	version int,
	message string,
	status string,
) (*page.Page, error) {
	var p *response.Page

	if e := c.basic.PutV2Path(
		x,
		fmt.Sprintf("%s/%s", constant.ConfluencePage, identifier),
		page_put.NewWithStatus(
			identifier,
			title,
			body,
			version,
			message,
			status,
		).Encode(),
		&p,
	); e != nil {
		return nil, e
	}

	return page.New(p, c.host), nil
}
