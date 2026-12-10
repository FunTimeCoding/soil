package salt

import (
	"context"
	"github.com/funtimecoding/soil/pkg/provision/salt/basic/response/local_return"
)

func (c *Client) Local(
	x context.Context,
	glob string,
	function string,
	a []string,
) (map[string]local_return.LocalReturn, error) {
	return c.basic.LocalClient(x, glob, function, a)
}
