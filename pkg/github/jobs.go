package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/job"
	"github.com/funtimecoding/soil/pkg/github/refusal"
)

func (c *Client) Jobs(
	x context.Context,
	owner string,
	name string,
	run int64,
) ([]*job.Job, error) {
	result, _, e := c.client.Actions.ListWorkflowJobs(x, owner, name, run, nil)

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return job.NewSlice(result.Jobs), nil
}
