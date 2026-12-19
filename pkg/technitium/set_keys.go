package technitium

import (
	"context"
	"github.com/funtimecoding/soil/pkg/technitium/constant"
	"github.com/funtimecoding/soil/pkg/technitium/key"
	"net/url"
)

func (c *Client) SetKeys(x context.Context, v []*key.Key) error {
	return c.post(
		x,
		constant.SettingsSetPath,
		url.Values{constant.KeysParameter: {key.Encode(v)}},
	)
}
