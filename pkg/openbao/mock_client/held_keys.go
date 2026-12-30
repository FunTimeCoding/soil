package mock_client

import (
	"maps"
	"slices"
)

func (c *Client) HeldKeys(mount string) []string {
	return slices.Sorted(maps.Keys(c.mounted(mount).Key))
}
