package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/module_type_profile"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
)

func (c *Client) ModuleTypeProfiles(x context.Context) ([]*module_type_profile.Profile, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.ModuleTypeProfile, bool, error) {
			result, _, f := c.client.DcimAPI.DcimModuleTypeProfilesList(x).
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

	return module_type_profile.NewSlice(rows), nil
}
