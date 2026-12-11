package mock_client

import "github.com/funtimecoding/soil/pkg/docker/hub/tag"

func New() *Client {
	result := &Client{tags: map[string][]*tag.Tag{}}

	return result
}
