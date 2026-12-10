package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/host"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
)

func (c *Client) Hosts(
	x context.Context,
	phrase string,
) ([]*host.Host, error) {
	rows, e := searchRows[response.Host](x, c, constant.HostSearch, phrase)

	if e != nil {
		return nil, e
	}

	return host.NewSlice(rows), nil
}
