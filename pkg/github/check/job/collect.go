package job

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/check/job/option"
	"github.com/funtimecoding/soil/pkg/github/face"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/funtimecoding/soil/pkg/monitor"
)

func collect(
	x context.Context,
	c face.GitHubClient,
	o *option.Job,
) []*run.Run {
	return monitor.OnlyConcerns(
		c.MustRuns(x, true, o.Verbose && !o.Notation),
		o.All,
	)
}
