package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
	"github.com/funtimecoding/soil/pkg/opnsense/state"
)

func (c *Client) States(
	x context.Context,
	phrase string,
) ([]*state.State, error) {
	rows, e := searchRows[response.State](x, c, constant.StateQuery, phrase)

	if e != nil {
		return nil, e
	}

	return state.NewSlice(rows), nil
}
