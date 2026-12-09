package mock_client

import "github.com/funtimecoding/soil/pkg/failure"

func New() *Client {
	result := &Client{dashboards: map[string]map[string]any{}}
	result.failures = failure.New(result.Dashboards)

	return result
}
