package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/score"
)

func (c *Client) Score(
	_ context.Context,
	_ string,
	_ string,
) (*score.Score, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	result := score.Stub()
	result.HP = c.stats.HP
	result.MP = c.stats.MP
	result.XP = c.stats.XP + 10
	result.GP = c.stats.GP + 1
	result.Level = c.stats.Level

	return result, nil
}
