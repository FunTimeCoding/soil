package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/repository"
)

func (c *Client) ActionRepository(x context.Context) ([]*repository.Repository, error) {
	var result []*repository.Repository
	u, e := c.User(x)

	if e != nil {
		return nil, e
	}

	codes, f := c.SearchCode(
		x,
		"actions/checkout user:%s in:file language:yaml",
		u.Name,
	)

	if f != nil {
		return nil, f
	}

	seen := map[int64]bool{}

	for _, o := range codes {
		r := o.Raw.Repository

		if seen[r.GetID()] {
			continue
		}

		seen[r.GetID()] = true
		result = append(result, repository.New(r))
	}

	return result, nil
}
