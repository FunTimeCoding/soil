package mock_client

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/response"
)

func (c *Client) CreateTab(context.Context, bool) (string, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.tabs++
	result := fmt.Sprintf("tab-%d", c.tabs)
	c.contexts = append(
		c.contexts,
		response.NewContext(result, constant.LadybirdBlankLocator),
	)

	return result, nil
}
