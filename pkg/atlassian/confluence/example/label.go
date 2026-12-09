package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func Label() {
	c := confluence.NewEnvironment()
	defer c.Close()
	x := context.Background()
	f := constant.ConfluenceDense

	for _, l := range c.MustLabels(x) {
		console.Format("Label: %+v\n", l)
	}

	c.SetLabels([]string{"favourite"})

	for _, o := range c.MustLabeled(x) {
		console.Line(o.Format(f))
	}
}
