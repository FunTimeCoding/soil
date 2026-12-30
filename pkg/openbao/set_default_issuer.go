package openbao

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) SetDefaultIssuer(
	x context.Context,
	mount string,
	identifier string,
) error {
	_, e := c.write(
		x,
		join.Slash([]string{mount, constant.DefaultIssuerPath}),
		map[string]any{constant.DefaultField: identifier},
	)

	return e
}
