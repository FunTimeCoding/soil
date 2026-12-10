package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/module_type_profile"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ModuleTypeProfiles(x context.Context) ([]*module_type_profile.Profile, error) {
	result, _, e := c.client.DcimAPI.DcimModuleTypeProfilesList(x).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return module_type_profile.NewSlice(result.Results), nil
}
