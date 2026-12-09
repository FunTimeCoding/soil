package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) PowerState(x context.Context) (*response.PowerState, error) {
	return enumerate[response.PowerState](
		x,
		c,
		constant.AssociatedPowerResource,
	)
}
