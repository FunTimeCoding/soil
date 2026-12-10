package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/module_type_profile"
)

func (c *Client) ModuleTypeProfiles(context.Context) ([]*module_type_profile.Profile, error) {
	return nil, c.Failure
}
