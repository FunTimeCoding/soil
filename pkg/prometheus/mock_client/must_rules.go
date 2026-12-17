package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) MustRules(x context.Context) *rule_list.List {
	result, e := c.Rules(x)
	errors.PanicOnError(e)

	return result
}
