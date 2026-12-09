package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Setup(x context.Context) (*response.Setup, error) {
	return get[response.Setup](x, c, constant.SetupResource)
}
