package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/gear"
)

func (c *Client) UserGear(x context.Context) (*gear.Gear, error) {
	result, e := c.user(x)

	if e != nil {
		return nil, e
	}

	return result.Items.Gear, nil
}
