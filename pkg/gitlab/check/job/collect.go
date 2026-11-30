package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gitlab/check/job/option"
	"github.com/funtimecoding/soil/pkg/gitlab/face"
	"github.com/funtimecoding/soil/pkg/gitlab/job"
	"github.com/funtimecoding/soil/pkg/monitor"
)

func collect(
	c face.GitLabClient,
	o *option.Job,
) []*job.Job {
	return monitor.OnlyConcerns(c.MustJobs(context.Background()), o.All)
}
