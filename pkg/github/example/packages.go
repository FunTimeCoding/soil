package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github"
	"github.com/funtimecoding/soil/pkg/github/constant"
)

func Packages(x context.Context) {
	c := github.NewEnvironment()
	defer c.Close()
	f := constant.Format

	for _, p := range c.MustPackages(x, constant.Namespace) {
		console.Format("Package: %s\n", p.Format(f))

		for _, v := range c.MustPackageVersions(x, p.Name) {
			console.Format("  Image: %s\n", v.Format(f))
		}
	}
}
