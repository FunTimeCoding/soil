package github

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) SearchRepository(
	x context.Context,
	query string,
	a ...any,
) ([]*repository.Repository, error) {
	if len(a) > 0 {
		query = fmt.Sprintf(query, a...)
	}

	result, _, e := c.client.Search.Repositories(x, query, nil)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return repository.NewSlice(result.Repositories), nil
}
