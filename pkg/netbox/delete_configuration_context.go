package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
)

func (c *Client) DeleteConfigurationContext(
	x context.Context,
	name string,
) error {
	v, e := c.ConfigurationContext(x, name)

	if e != nil {
		return e
	}

	return c.rawRequest(
		x,
		http.MethodDelete,
		fmt.Sprintf("%s%d/", constant.ConfigurationContextPath, v.Identifier),
		nil,
		nil,
	)
}
