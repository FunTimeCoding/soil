package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
)

func Page() {
	c := confluence.NewEnvironment()
	defer c.Close()
	x := context.Background()
	s := c.DefaultSpace()
	p := c.DefaultPage()

	if false {
		a := c.MustSpacePage(x, s, stringsConstant.UpperCharlie)
		c.MustDelete(x, a.Identifier)
		c.MustImport(x, s, p, "fixture/wiki/example/", "Charlie.json")
	}
}
