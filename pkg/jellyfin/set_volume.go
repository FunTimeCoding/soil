package jellyfin

import (
	"context"
	"fmt"
)

func (c *Client) SetVolume(
	x context.Context,
	sessionIdentifier string,
	level int,
) error {
	return c.basic.Post(
		x,
		fmt.Sprintf("/Sessions/%s/Command", sessionIdentifier),
		nil,
		map[string]any{
			"Name":      "SetVolume",
			"Arguments": map[string]string{"Volume": fmt.Sprint(level)},
		},
	)
}
