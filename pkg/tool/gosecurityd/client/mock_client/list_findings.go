package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/types/score_minimum"
)

func (c *Client) ListFindings(
	_ context.Context,
	p *client.ListFindingsParams,
) ([]*client.FindingGroup, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if c.failure != nil {
		return nil, c.failure
	}

	lowest := score_minimum.Minimum(0)

	if p != nil {
		lowest = convert.Minimum(p.Score)
	}

	result := []*client.FindingGroup{}

	for _, g := range c.groups {
		if lowest.Admits(score(g.Score)) {
			result = append(result, g)
		}
	}

	return result, nil
}
