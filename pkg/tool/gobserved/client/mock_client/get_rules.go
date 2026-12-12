package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

func (c *Client) GetRules(
	_ context.Context,
	p *client.GetRulesParams,
) (*client.RuleResult, error) {
	c.RulesAsked = append(c.RulesAsked, *p)

	if c.Failure != nil {
		return nil, c.Failure
	}

	result := c.Rules

	return &result, nil
}
