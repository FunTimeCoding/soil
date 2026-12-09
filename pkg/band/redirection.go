package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Redirection(x context.Context) (*response.Redirection, error) {
	return get[response.Redirection](x, c, constant.RedirectionResource)
}
