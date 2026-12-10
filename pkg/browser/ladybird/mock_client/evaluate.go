package mock_client

import (
	"context"
	"encoding/json"
)

func (c *Client) Evaluate(
	_ context.Context,
	context string,
	expression string,
) (json.RawMessage, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, e := c.find(context); e != nil {
		return nil, e
	}

	if result, okay := c.results[expression]; okay {
		return result, nil
	}

	return json.RawMessage(`{"type":"undefined"}`), nil
}
