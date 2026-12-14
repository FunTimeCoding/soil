package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/loki/message"

func New() *Client {
	return &Client{answers: map[string][]*message.Message{}}
}
