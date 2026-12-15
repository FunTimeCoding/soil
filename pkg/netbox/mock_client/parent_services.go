package mock_client

import "github.com/funtimecoding/soil/pkg/netbox/service"

func (c *Client) parentServices(
	parentType string,
	parent string,
) []*service.Service {
	var result []*service.Service

	for _, s := range c.services {
		if s.ParentType == parentType && s.Parent == parent {
			result = append(result, s)
		}
	}

	return result
}
