package clean

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/remote"
	"github.com/funtimecoding/soil/pkg/gitlab/types/project_query"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/lab"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
)

func Lab(
	x context.Context,
	o *option.Clean,
	origin *remote.Remote,
) error {
	remoteLocator := git.ParseLocator(origin.Locator)

	if remoteLocator == nil {
		return fmt.Errorf("could not parse remote locator: %s", origin.Locator)
	}

	namespace, repository := git.ParseProject(remoteLocator.Path)
	c := o.GitLab(o.GitLabHost)
	defer c.Close()
	p := c.MustProject(
		x,
		project_query.New().Path(join.Slash([]string{namespace, repository})),
	)

	if o.Verbose {
		console.Format("Project: %d %s %s\n", p.Identifier, p.Namespace, p.Name)
	}

	lab.Pipeline(x, o, c, p)
	lab.Registry(x, c, p)
	lab.Package(x, c, p)
	lab.Tag(x, c, p)
	git.Fetch(x, o.Directory)

	return nil
}
