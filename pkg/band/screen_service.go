package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) ScreenService(
	x context.Context,
) (*response.ScreenService, error) {
	return enumerate[response.ScreenService](
		x,
		c,
		constant.ScreenServiceResource,
	)
}
