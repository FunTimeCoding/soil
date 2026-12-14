package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/loki/message"

func (c *Client) Answer(
	query string,
	messages ...*message.Message,
) {
	c.answers[query] = messages
}
