package mock_client

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func (c *Client) buildService(v *netbox.Service) *service.Service {
	v.Parent = map[string]any{
		constant.NameField: c.parentName(v.ParentObjectType, v.ParentObjectId),
	}

	return service.New(v)
}
