package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/grafana"
)

func Read() {
	x := context.Background()
	c := grafana.NewEnvironment()
	console.Line("Folders")
	folders, e := c.Folders(x)
	errors.PanicOnError(e)

	for _, o := range folders {
		console.Format("  %s\n", o.Title)
	}

	console.Line("Dashboards")
	dashboards, f := c.Dashboards(x)
	errors.PanicOnError(f)

	for _, d := range dashboards {
		console.Format("  %s %s\n", d.Identifier, d.Title)
	}

	h, g := c.HomeDashboard(x)
	errors.PanicOnError(g)
	console.Format("Home: %s\n", h)
}
