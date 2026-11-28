package ladybird

import "encoding/json"

func (c *Client) send(
	method string,
	parameters any,
) (json.RawMessage, error) {
	return c.exchange(method, parameters, refusal)
}
