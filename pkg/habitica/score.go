package habitica

import (
	"context"
	"github.com/funtimecoding/soil/pkg/habitica/score"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func (c *Client) Score(
	x context.Context,
	taskIdentifier string,
	direction string,
) (*score.Score, error) {
	if direction == "" {
		direction = "up"
	}

	var result *score.Score
	e := c.basic.Post(
		x,
		join.Empty("/tasks/", taskIdentifier, "/score/", direction),
		nil,
		nil,
		&result,
	)

	return result, e
}
