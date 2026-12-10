package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response"
)

func (c *Client) Keys(x context.Context) (*response.KeysReturn, error) {
	return c.basic.ListKeys(x)
}
