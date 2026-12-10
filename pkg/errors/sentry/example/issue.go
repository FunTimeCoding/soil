package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	consoleConstant "github.com/funtimecoding/soil/pkg/console/constant"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	"github.com/funtimecoding/soil/pkg/strings/split"
	"github.com/funtimecoding/soil/pkg/system/environment"
)

func Issue() {
	x := context.Background()
	c := sentry.NewEnvironment()
	defer c.Close()
	f := consoleConstant.ColorFormat.Copy()

	for _, i := range c.MustIssuesSimple(
		x,
		environment.Required(constant.OrganizationEnvironment),
		split.Comma(environment.Required(constant.ProjectEnvironment)),
		true,
	) {
		console.Format("Issue: %s\n", i.Format(f))
	}

	if false {
		for _, o := range c.MustOrganizations(x) {
			console.Format("Organization: %s\n", o.Name)

			for _, p := range c.MustOrganizationProjects(x, o.Slug) {
				console.Format("Project: %s\n", p.Name)

				for _, i := range c.MustIssues(
					x,
					o.Slug,
					p.Identifier,
					constant.PeriodFortnight,
				) {
					console.Format("Issue: %s\n", i.Format(f))
				}
			}
		}
	}
}
