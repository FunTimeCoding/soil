package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/netbox/module_type_profile"
)

func (c *Client) MustModuleTypeProfiles(x context.Context) []*module_type_profile.Profile {
	result, e := c.ModuleTypeProfiles(x)
	errors.Panic(e)

	return result
}
