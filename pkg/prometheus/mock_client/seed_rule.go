package mock_client

import "github.com/funtimecoding/soil/pkg/prometheus/rule"

func (c *Client) SeedRule(r *rule.Rule) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.rules = append(c.rules, r)
}
