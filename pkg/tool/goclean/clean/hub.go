package clean

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/remote"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/hub"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
)

func Hub(
	x context.Context,
	o *option.Clean,
	r *remote.Remote,
) error {
	l := git.ParseLocator(r.Locator)

	if l == nil {
		return fmt.Errorf("could not parse remote locator: %s", r.Locator)
	}

	namespace, repository := git.ParseProject(l.Path)
	c := o.GitHub()
	defer c.Close()

	if e := hub.Tag(x, c, namespace, repository); e != nil {
		return e
	}

	git.Fetch(x, o.Directory)
	hub.Run(x, c, namespace, repository)
	hub.Image(x, c, namespace, repository)

	return nil
}
