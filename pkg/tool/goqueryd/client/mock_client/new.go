package mock_client

import "github.com/funtimecoding/soil/pkg/tool/goqueryd/generated/client"

func New() *Client {
	result := &Client{documents: map[string]*client.SearchResult{}}

	return result
}
