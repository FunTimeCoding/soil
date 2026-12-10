package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
)

func (c *Client) CreateTab(
	_ context.Context,
	l string,
) (string, error) {
	if c.Failure != nil {
		return "", c.Failure
	}

	c.mutex.Lock()
	identifier := fmt.Sprintf("tab%d", len(c.tabs)+1)
	c.mutex.Unlock()
	c.add(identifier, "", l, constant.ChromiumPageTabType)

	return identifier, nil
}
