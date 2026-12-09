package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) GeneralSettings(
	x context.Context,
) (*response.GeneralSettings, error) {
	return get[response.GeneralSettings](x, c, constant.GeneralSettingsResource)
}
