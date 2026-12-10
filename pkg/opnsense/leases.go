package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/lease"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
)

func (c *Client) Leases(
	x context.Context,
	phrase string,
) ([]*lease.Lease, error) {
	rows, e := searchRows[response.Lease](x, c, constant.LeaseSearch, phrase)

	if e != nil {
		return nil, e
	}

	return lease.NewSlice(rows), nil
}
