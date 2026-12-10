package mock_client

import "github.com/funtimecoding/soil/pkg/failure"

func New() *Client {
	result := &Client{
		dashboards: map[string]map[string]any{},
		editors:    map[string]string{},
		placed:     map[string]string{},
	}
	result.failures = failure.New(result.Dashboards)

	return result
}
