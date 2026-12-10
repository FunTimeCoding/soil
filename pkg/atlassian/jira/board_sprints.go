package jira

import (
	"context"
	"github.com/andygrunwald/go-jira"
	"github.com/funtimecoding/soil/pkg/integers"
)

func (c *Client) BoardSprints(
	x context.Context,
	identifier int,
) ([]*jira.Sprint, error) {
	v, r, e := c.client.Board.GetAllSprintsWithContext(
		x,
		integers.ToString(identifier),
	)

	if e != nil {
		return nil, WrapError(r, e)
	}

	var result []*jira.Sprint

	for _, s := range v {
		result = append(result, &s)
	}

	return result, nil
}
