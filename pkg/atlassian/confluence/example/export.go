package example

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors"
)

func Export(x context.Context) {
	c := confluence.NewEnvironment()
	defer c.Close()
	f := constant.ConfluenceDense
	parent := c.MustSpacePage(x, c.DefaultSpace(), c.DefaultPage())

	for _, child := range c.MustChildPages(x, parent.Identifier) {
		p, e := c.Page(x, child.Identifier)
		errors.PanicOnError(e)
		console.Line(p.Format(f))
		c.Export(p, fmt.Sprintf("fixture/wiki/example/%s.json", p.Name))
	}
}
