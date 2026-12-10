package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/manufacturer"
)

func (c *Client) Manufacturer(
	x context.Context,
	n string,
) (*manufacturer.Manufacturer, error) {
	result, e := c.Manufacturers(x)

	if e != nil {
		return nil, e
	}

	for _, m := range result {
		if m.Name == n {
			return m, nil
		}
	}

	return nil, not_found.New(constant.ManufacturerKind, n)
}
