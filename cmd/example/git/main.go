package main

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/git/example"
	github "github.com/funtimecoding/soil/pkg/github/example"
	gitlabClient "github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/gitlab/check/clean_job"
	gitlab "github.com/funtimecoding/soil/pkg/gitlab/example"
	"github.com/funtimecoding/soil/pkg/gitlab/example/graph_query"
	"github.com/funtimecoding/soil/pkg/interrupt"
)

func main() {
	interrupt.Run(
		func(x context.Context) {
			github.LatestTags(x)

			if false {
				gitlab.Registry(x)
				example.BuildInformation()
				c := gitlabClient.NewEnvironment()
				defer c.Close()
				errors.PanicOnError(clean_job.Check(x, c, ""))
				gitlab.BranchRequest(x)
				gitlab.CloneAll(x)
				gitlab.Feature(x)
				gitlab.File(x)
				graph_query.Query(x)
				gitlab.Issue(x)
				gitlab.MergeRequest(x)
				gitlab.Project(x)
				gitlab.Runner(x)
				gitlab.Search(x)
				github.BranchRequest(x)
				github.CleanJob(x)
				github.Packages(x)
				github.PullRequest(x)
				github.Search(x)
			}
		},
	)
}
