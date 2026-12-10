package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) Equip(
	x context.Context,
	key string,
) error {
	return c.basic.PostDiscard(x, join.Empty("/user/equip/equipped/", key))
}
