package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/user"
)

func (c *Client) User(x context.Context) (*user.User, error) {
	result, _, e := c.client.Users.Get(x, "")

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return user.New(result), nil
}
