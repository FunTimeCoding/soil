package opnsense

import (
	"context"
	"github.com/funtimecoding/soil/pkg/opnsense/constant"
	"github.com/funtimecoding/soil/pkg/opnsense/response"
	"github.com/funtimecoding/soil/pkg/opnsense/source_nat"
)

func (c *Client) SourceNatRules(
	x context.Context,
	phrase string,
) ([]*source_nat.Rule, error) {
	rows, e := searchRows[response.SourceNatRule](
		x,
		c,
		constant.SourceNatSearch,
		phrase,
	)

	if e != nil {
		return nil, e
	}

	return source_nat.NewSlice(rows), nil
}
