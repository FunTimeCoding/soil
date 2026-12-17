package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/argument"
	argumentConstant "github.com/funtimecoding/soil/pkg/argument/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/gitlab"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
	"github.com/funtimecoding/soil/pkg/strings/join"
)

func File(x context.Context) {
	a := argument.NewSimple("gitlab-file")
	a.String(argumentConstant.Owner, "", "group or user")
	a.String(argumentConstant.Repository, "", "repository name")
	a.String(argumentConstant.Branch, "", "branch name")
	a.String(argumentConstant.File, "", "file path")
	a.ParseSimple()
	owner := a.GetString(argumentConstant.Owner)
	repository := a.GetString(argumentConstant.Repository)
	branch := a.GetString(argumentConstant.Branch)
	file := a.GetString(argumentConstant.File)
	g := gitlab.NewEnvironment()
	defer g.Close()
	p := g.MustProject(
		x,
		project_query.New().Path(join.Slash([]string{owner, repository})),
	)
	f := g.MustFile(x, p.Identifier, branch, file)
	console.Format("File: %+v\n", f)
}
