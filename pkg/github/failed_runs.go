package github

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/run"
)

func (c *Client) FailedRuns(x context.Context, verbose bool) ([]*run.Run, error) {
	var result []*run.Run
	runs, e := c.Runs(x, true, verbose)

	if e != nil {
		return nil, e
	}

	for _, r := range runs {
		for _, j := range r.Jobs {
			if j.Fail() {
				result = append(result, r)
			}
		}
	}

	return result, nil
}
