package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/generated/client"

func New() *Client {
	result := &Client{
		Result:    &client.QueryResult{},
		Execution: &client.Execution{},
	}

	return result
}
