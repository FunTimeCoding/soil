package mock_client

import "github.com/funtimecoding/soil/pkg/openbao/mock_client/certificate_engine"

func (c *Client) mounted(mount string) *certificate_engine.Engine {
	result, okay := c.engines[mount]

	if !okay {
		result = certificate_engine.New()
		c.engines[mount] = result
	}

	return result
}
