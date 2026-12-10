package linkace

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/linkace/link"
	"github.com/funtimecoding/soil/pkg/linkace/response"
)

func (c *Client) Link(
	x context.Context,
	identifier int,
) (*link.Link, error) {
	var r response.Link

	if e := c.basic.Get(
		x,
		fmt.Sprintf("links/%d", identifier),
		nil,
		&r,
	); e != nil {
		return nil, e
	}

	return link.New(r, c.host), nil
}
