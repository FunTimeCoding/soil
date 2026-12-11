package mock_client

import "github.com/funtimecoding/soil/pkg/browser/face"

func New() *Client {
	result := &Client{pages: make(map[string]face.ChromiumProtocolClient)}

	return result
}
