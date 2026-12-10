package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
)

func (c *Client) DeleteChoiceSet(
	x context.Context,
	name string,
) error {
	v, e := c.ChoiceSet(x, name)

	if e != nil {
		return e
	}

	return c.rawRequest(
		x,
		http.MethodDelete,
		fmt.Sprintf("%s%d/", constant.ChoiceSetPath, v.Identifier),
		nil,
		nil,
	)
}
