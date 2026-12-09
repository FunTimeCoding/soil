package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) ScreenSettings(
	x context.Context,
) (*response.ScreenSettings, error) {
	return get[response.ScreenSettings](x, c, constant.ScreenSettingsResource)
}
