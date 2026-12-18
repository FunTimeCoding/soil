package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/constant"
	"github.com/funtimecoding/soil/pkg/github/refusal"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/google/go-github/v93/github"
)

func (c *Client) ProjectRuns(
	x context.Context,
	owner string,
	name string,
) ([]*run.Run, error) {
	var result []*run.Run
	o := &github.ListWorkflowRunsOptions{PerPage: constant.MaximumPerPage}

	for {
		page, r, e := c.client.Actions.ListRepositoryWorkflowRuns(
			x,
			owner,
			name,
			o,
		)

		if e != nil {
			return nil, refusal.Classify(e)
		}

		result = append(result, run.NewSlice(page.WorkflowRuns)...)

		if r.NextPage == 0 {
			break
		}

		o.Page = r.NextPage
	}

	for _, s := range result {
		s.Validate()
	}

	return result, nil
}
