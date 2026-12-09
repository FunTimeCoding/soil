package band

import (
	"context"
	"github.com/funtimecoding/soil/pkg/band/constant"
	"github.com/funtimecoding/soil/pkg/band/response"
)

func (c *Client) Consent(x context.Context) (*response.Consent, error) {
	return get[response.Consent](x, c, constant.ConsentResource)
}
