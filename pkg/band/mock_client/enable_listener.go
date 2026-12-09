package mock_client

import (
	"context"
	gobanddConstant "github.com/funtimecoding/soil/pkg/tool/gobandd/constant"
)

func (c *Client) EnableListener(context.Context) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.listener = true
	c.writes = append(c.writes, gobanddConstant.ListenerWrite)

	return nil
}
