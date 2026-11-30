package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goatlassiand/generated/client"
)

func (c *Client) ListOpenIssues(
	_ context.Context,
	_ string,
) ([]*client.JiraIssue, error) {
	return nil, c.Failure
}
