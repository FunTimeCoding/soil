package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/module"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Modules(x context.Context) ([]*module.Module, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Module, bool, error) {
			result, _, f := c.client.DcimAPI.DcimModulesList(x).
				Limit(limit).
				Offset(offset).
				Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return module.NewSlice(rows), nil
}
