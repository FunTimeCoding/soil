package jellyfin

import (
	"context"
	"fmt"
	"net/url"
)

func (c *Client) PlaybackCommand(
	x context.Context,
	sessionIdentifier string,
	command string,
	seekPositionTicks int64,
) error {
	v := url.Values{}

	if seekPositionTicks > 0 {
		v.Set("seekPositionTicks", fmt.Sprint(seekPositionTicks))
	}

	return c.basic.Rejecting().Post(
		x,
		fmt.Sprintf("/Sessions/%s/Playing/%s", sessionIdentifier, command),
		v,
		nil,
	)
}
