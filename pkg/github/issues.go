package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/issue"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/google/go-github/v93/github"
)

func (c *Client) Issues(x context.Context) ([]*issue.Issue, error) {
	result, _, e := c.client.Issues.ListAllIssues(
		x,
		&github.ListAllIssuesOptions{Filter: "subscribed"},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return issue.NewSlice(result), nil
}
