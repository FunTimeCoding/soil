package mock_client

import "github.com/funtimecoding/soil/pkg/tool/goclauded/types/target"

func New() *Client {
	result := &Client{sessions: []*target.Target{}}

	return result
}
