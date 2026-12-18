package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/github/job"
	"github.com/funtimecoding/soil/pkg/github/repository"
	"github.com/funtimecoding/soil/pkg/github/run"
	"github.com/funtimecoding/soil/pkg/github/workflow"
)

type ActionClient interface {
	ActionRepository(x context.Context) ([]*repository.Repository, error)
	DeleteRun(
		x context.Context,
		owner string,
		name string,
		run int64,
	) error
	FailedRuns(x context.Context, verbose bool) ([]*run.Run, error)
	Jobs(
		x context.Context,
		owner string,
		name string,
		run int64,
	) ([]*job.Job, error)
	LatestRuns(x context.Context, owner, repo string) ([]*run.Run, error)
	MustActionRepository(x context.Context) []*repository.Repository
	MustDeleteRun(
		x context.Context,
		owner string,
		name string,
		run int64,
	)
	MustJobs(
		x context.Context,
		owner string,
		name string,
		run int64,
	) []*job.Job
	MustProjectRuns(
		x context.Context,
		owner string,
		name string,
	) []*run.Run
	MustRuns(
		x context.Context,
		loadJobs bool,
		verbose bool,
	) []*run.Run
	MustWorkflows(
		x context.Context,
		owner string,
		name string,
	) []*workflow.Workflow
	ProjectRuns(
		x context.Context,
		owner string,
		name string,
	) ([]*run.Run, error)
	Runs(
		x context.Context,
		loadJobs bool,
		verbose bool,
	) ([]*run.Run, error)
	Workflows(
		x context.Context,
		owner string,
		name string,
	) ([]*workflow.Workflow, error)
}
