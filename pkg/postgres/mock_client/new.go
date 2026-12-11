package mock_client

import "github.com/funtimecoding/soil/pkg/relational/types/result"

func New() *Client {
	c := &Client{results: make(map[string]*result.Result)}

	return c
}
