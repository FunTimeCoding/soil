package ladybird

import (
	"context"
	"encoding/json"
)

func (c *Client) send(
	x context.Context,
	method string,
	parameters any,
) (json.RawMessage, error) {
	return c.exchange(x, method, parameters, refusal)
}
