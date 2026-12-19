package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/technitium/constant"
	"github.com/funtimecoding/soil/pkg/technitium/key"
	"github.com/funtimecoding/soil/pkg/technitium/response"
)

func (c *Client) Keys(x context.Context) ([]*key.Key, error) {
	var result response.Settings

	return result.Keys, c.get(x, constant.SettingsGetPath, &result)
}
