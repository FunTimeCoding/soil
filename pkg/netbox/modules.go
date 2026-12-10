package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/module"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) Modules(x context.Context) ([]*module.Module, error) {
	result, _, e := c.client.DcimAPI.DcimModulesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return module.NewSlice(result.Results), nil
}
