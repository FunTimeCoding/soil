package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
)

func (c *Client) OpenUserIssues(x context.Context) ([]*issue.Issue, error) {
	u, e := c.User(x)

	if e != nil {
		return nil, e
	}

	return c.SearchIssue(x, "is:open is:issue author:%s", u.Name)
}
