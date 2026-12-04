package mock_client

import "github.com/funtimecoding/soil/pkg/git/constant"

func (c *Client) Revision() string {
	if c.head == "" {
		return ""
	}

	return c.head[:constant.HashLength]
}
