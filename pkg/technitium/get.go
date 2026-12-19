package technitium

import (
	"context"
	"encoding/json"
)

func (c *Client) get(
	x context.Context,
	path string,
	result any,
) error {
	payload, e := c.basic.Get(x, path)

	if e != nil {
		return e
	}

	return json.Unmarshal(payload, result)
}
