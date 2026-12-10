package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response/local_return"
)

func (c *Client) Highstate(
	x context.Context,
	target string,
) (map[string]local_return.LocalReturn, error) {
	return c.Local(x, target, constant.SaltHighstate, nil)
}
