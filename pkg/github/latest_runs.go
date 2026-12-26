package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/google/go-github/v94/github"
)

func (c *Client) LatestRuns(
	x context.Context,
	owner, repo string,
) ([]*run.Run, error) {
	page, _, e := c.client.Actions.ListRepositoryWorkflowRuns(
		x,
		owner,
		repo,
		&github.ListWorkflowRunsOptions{PerPage: 100},
	)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return run.NewSlice(page.WorkflowRuns), nil
}
