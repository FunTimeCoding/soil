package opsgenie

import "github.com/funtimecoding/soil/pkg/face"

func (c *Client) TeamAlias(f face.SliceAlias) {
	c.teamAlias = f
}
