package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
	"testing"
)

func New(t *testing.T) *Client {
	t.Helper()
	result := &Client{
		HostEntries: map[string][]client.Entry{},
		Passwords:   map[string]string{},
	}
	t.Cleanup(result.Close)

	return result
}
