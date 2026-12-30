package openbao

import (
	"context"
	"github.com/funtimecoding/soil/pkg/openbao/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) DefaultIssuer(
	x context.Context,
	mount string,
) (string, error) {
	s, e := c.fetch(x, join.Slash([]string{mount, constant.DefaultIssuerPath}))

	if e != nil {
		return "", e
	}

	return field(s, constant.DefaultField), nil
}
