package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/prometheus/rule/rule_list"
)

func (c *Client) Rules(x context.Context) (*rule_list.List, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()
	result := rule_list.New()

	for _, r := range c.rules {
		result.Add(r)
	}

	return result, nil
}
