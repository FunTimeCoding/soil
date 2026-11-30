package clean

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/remote"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/lab"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
)

func Lab(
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
	x := context.Background()
	p := c.MustProjectByName(x, namespace, repository)

	if o.Verbose {
		console.Format("Project: %d %s %s\n", p.Identifier, p.Namespace, p.Name)
	}

	lab.Pipeline(x, o, c, p)
	lab.Registry(x, c, p)
	lab.Package(x, c, p)
	lab.Tag(x, c, p)
	git.Fetch(o.Directory)

	return nil
}
