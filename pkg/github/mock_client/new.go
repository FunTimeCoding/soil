package mock_client

import "github.com/funtimecoding/soil/pkg/github/run"

func New() *Client {
	result := &Client{runs: make(map[string][]*run.Run)}

	return result
}
