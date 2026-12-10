package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/alias"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
)

func (c *Client) Aliases(
	x context.Context,
	phrase string,
) ([]*alias.Alias, error) {
	rows, e := searchRows[response.Alias](x, c, constant.AliasSearch, phrase)

	if e != nil {
		return nil, e
	}

	return alias.NewSlice(rows), nil
}
