package gitlab

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/gitlab/job"
)

func (c *Client) enrichJob(
	x context.Context,
	j *job.Job,
) (*job.Job, error) {
	identifier := j.ProjectIdentifier()

	if identifier == 0 {
		return nil, unexpected.Format("job %d has no project", j.Identifier)
	}

	p, e := c.cachedProject(x, identifier)

	if e != nil {
		return nil, e
	}

	j.Project = p

	if f := c.enrichJobCommon(x, j); f != nil {
		return nil, f
	}

	return j, nil
}
