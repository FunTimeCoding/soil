package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/response"
	"strconv"
)

func (c *Client) LinksPage(
	x context.Context,
	p int,
) (*page.Page[*link.Link], error) {
	var r response.LinkPage

	if e := c.basic.Get(
		x,
		"links",
		map[string]string{"page": strconv.Itoa(p)},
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
