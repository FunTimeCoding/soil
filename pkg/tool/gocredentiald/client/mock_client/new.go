package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"

func New() *Client {
	result := &Client{
		HostEntries: map[string][]client.Entry{},
		Passwords:   map[string]string{},
	}

	return result
}
