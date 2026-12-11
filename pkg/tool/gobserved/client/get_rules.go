package client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
	"github.com/funtimecoding/soil/pkg/web/refusal"
)

func (c *Client) GetRules(
	x context.Context,
	p *client.GetRulesParams,
) (*client.RuleResult, error) {
	r, e := c.client.GetRulesWithResponse(x, p)

	if e != nil {
		return nil, e
	}

	if r.JSON200 == nil {
		return nil, refusal.New("rules", r.HTTPResponse, r.Body)
	}

	return r.JSON200, nil
}
