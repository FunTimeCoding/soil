package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/response"
	"strconv"
)

func (c *Client) SearchPage(
	x context.Context,
	query string,
	p int,
) (*page.Page[*link.Link], error) {
	var r response.LinkPage

	if e := c.basic.Get(
		x,
		"search/links",
		map[string]string{"query": query, "page": strconv.Itoa(p)},
		&r,
	); e != nil {
		return nil, e
	}

	return &page.Page[*link.Link]{
		Items:       link.NewSlice(r.Payload, c.host),
		Total:       r.Total,
		CurrentPage: r.CurrentPage,
		LastPage:    r.LastPage,
		PageSize:    r.PageSize,
	}, nil
}
