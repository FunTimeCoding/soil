package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
)

func Organization() {
	x := context.Background()
	c := sentry.NewEnvironment()
	defer c.Close()

	for _, o := range c.MustOrganizations(x) {
		console.Format("Organization: %+v\n", o)

		for _, t := range c.MustTeams(x, o.Slug) {
			console.Format("Team: %+v\n", t)
		}
	}
}
