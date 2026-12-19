package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/configuration_context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ConfigurationContexts(x context.Context) ([]*configuration_context.Context, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ConfigContext, bool, error) {
			result, _, f := c.client.ExtrasAPI.ExtrasConfigContextsList(x).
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

	return configuration_context.NewSlice(rows), nil
}
