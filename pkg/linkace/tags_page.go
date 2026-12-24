package linkace

import (
	"context"
	"github.com/funtimecoding/soil/pkg/linkace/page"
	"github.com/funtimecoding/soil/pkg/linkace/response"
	"github.com/funtimecoding/soil/pkg/linkace/tag"
	"strconv"
)

func (c *Client) TagsPage(
	x context.Context,
	p int,
) (*page.Page[*tag.Tag], error) {
	var r response.TagPage

	if e := c.basic.Get(
		x,
		"tags",
		map[string]string{"page": strconv.Itoa(p)},
		&r,
	); e != nil {
		return nil, e
	}

	return &page.Page[*tag.Tag]{
		Items:       tag.NewSlice(r.Payload, c.host),
		Total:       r.Total,
		CurrentPage: r.CurrentPage,
		LastPage:    r.LastPage,
		PageSize:    r.PageSize,
	}, nil
}
