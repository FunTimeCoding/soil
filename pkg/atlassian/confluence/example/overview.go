package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func Overview(x context.Context) {
	c := confluence.NewEnvironment(confluence.WithVerbose(true))
	defer c.Close()
	f := constant.ConfluenceFormat
	console.Line("Space")

	for _, s := range c.MustSpaces(x) {
		console.Line(s.Format(f))
	}

	console.Line("Page")
	space := c.MustSpace(x, c.DefaultSpace())

	for _, a := range c.MustSpacePages(x, space.Identifier) {
		console.Line(a.Format(f))
	}
}
