package opsgenie

import "github.com/funtimecoding/soil/pkg/face"

func (c *Client) NameAlias(f face.StringAlias) {
	c.nameAlias = f
}
