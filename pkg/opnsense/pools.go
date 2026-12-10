package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/pool"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
)

func (c *Client) Pools(
	x context.Context,
	phrase string,
) ([]*pool.Pool, error) {
	rows, e := searchRows[response.Pool](x, c, constant.PoolSearch, phrase)

	if e != nil {
		return nil, e
	}

	return pool.NewSlice(rows), nil
}
