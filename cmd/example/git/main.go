package main

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/git/example"
	github "github.com/funtimecoding/soil/pkg/github/example"
	gitlabClient "github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/gitlab/check/clean_job"
	gitlab "github.com/funtimecoding/soil/pkg/gitlab/example"
	"github.com/funtimecoding/soil/pkg/gitlab/example/graph_query"
)

func main() {
	github.LatestTags()

	if false {
		gitlab.Registry()
		example.BuildInformation()
		c := gitlabClient.NewEnvironment()
		defer c.Close()
		errors.PanicOnError(clean_job.Check(c, ""))
		gitlab.BranchRequest()
		gitlab.CloneAll()
		gitlab.Feature()
		gitlab.File()
		graph_query.Query()
		gitlab.Issue()
		gitlab.MergeRequest()
		gitlab.Project()
		gitlab.Runner()
		gitlab.Search()
		github.BranchRequest()
		github.CleanJob()
		github.Packages()
		github.PullRequest()
		github.Search()
	}
}
