package mock_client

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"testing"
)

func New(t *testing.T) *Client {
	t.Helper()
	result := &Client{pages: make(map[string]face.ChromiumProtocolClient)}
	t.Cleanup(result.Close)

	return result
}
