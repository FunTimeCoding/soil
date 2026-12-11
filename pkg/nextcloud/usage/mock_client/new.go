package mock_client

import "github.com/funtimecoding/soil/pkg/nextcloud/usage"

func New() *Client {
	result := &Client{usage: usage.New(0, 0)}

	return result
}
