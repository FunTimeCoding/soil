package connection

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/instance/endpoint"

func (c *Connection) LinkEndpoint() *endpoint.Endpoint {
	if c.Link.Host != "" {
		return &c.Link
	}

	return &c.Endpoint
}
