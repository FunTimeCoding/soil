package gitlab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/constant"
	"github.com/funtimecoding/soil/pkg/gitlab/job"
	"gitlab.com/gitlab-org/api/client-go/v3"
)

func (c *Client) RunnerJobs(
	x context.Context,
	runner int64,
	limit int,
) ([]*job.Job, error) {
	var result []*gitlab.Job
	number := int64(1)

	for {
		page, _, e := c.client.Runners.ListRunnerJobs(
			runner,
			&gitlab.ListRunnerJobsOptions{
				PerPage: constant.PerPage100,
				Page:    number,
				OrderBy: new(constant.Identifier),
				Sort:    new(constant.Descending),
			},
			gitlab.WithContext(x),
		)

		if e != nil {
			return nil, wrapError(e)
		}

		result = append(result, page...)

		if int64(len(page)) < constant.PerPage100 {
			break
		}

		if limit > 0 && len(result) >= limit {
			result = job.Deduplicate(result)

			if len(result) >= limit {
				break
			}
		}

		number++
	}

	return c.enrichJobs(x, job.NewSlice(result))
}
