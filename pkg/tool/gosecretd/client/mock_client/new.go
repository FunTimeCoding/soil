package mock_client

import "github.com/funtimecoding/soil/pkg/openbao/mock_client"

func New() *Client {
	result := &Client{
		Secrets: map[string]map[string]string{},
		Vault:   mock_client.New(),
	}

	return result
}
