package clean

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/git"
	"github.com/funtimecoding/soil/pkg/git/remote"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/hub"
	"github.com/funtimecoding/soil/pkg/tool/goclean/clean/option"
)

func Hub(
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

	if e := hub.Tag(c, namespace, repository); e != nil {
		return e
	}

	git.Fetch(o.Directory)
	hub.Run(c, namespace, repository)
	hub.Image(c, namespace, repository)

	return nil
}
