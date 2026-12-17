package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) SimpleSilence(
	x context.Context,
	_ string,
	_ *rule_list.List,
) (string, error) {
	return "", c.failure
}
