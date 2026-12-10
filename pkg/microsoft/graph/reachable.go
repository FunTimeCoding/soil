package graph

import (
	"context"
	"github.com/funtimecoding/soil/pkg/microsoft/constant"
	"github.com/funtimecoding/soil/pkg/microsoft/graph/response"
	"net/url"
)

func (c *Client) Reachable(x context.Context) error {
	return c.Get(
		x,
		constant.ProfilePath,
		url.Values{constant.SelectFilter: {"id"}},
		response.NewProfile(),
	)
}
