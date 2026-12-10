package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/module_type"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ModuleTypes(x context.Context) ([]*module_type.Type, error) {
	result, _, e := c.client.DcimAPI.DcimModuleTypesList(x).Limit(
		constant.PageLimit,
	).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return module_type.NewSlice(result.Results), nil
}
