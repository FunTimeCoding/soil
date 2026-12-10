package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
)

func (c *Client) Configuration(x context.Context) (map[string]string, error) {
	result, r, e := c.client.GetClientConfig(
		x,
		constant.MattermostEmptyEntityTag,
	)

	return result, wrapError(r, e)
}
