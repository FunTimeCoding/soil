package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"
	"testing"
)

func New(t *testing.T) *Client {
	t.Helper()
	result := &Client{
		Result:    &client.QueryResult{},
		Execution: &client.Execution{},
	}
	t.Cleanup(result.Close)

	return result
}
