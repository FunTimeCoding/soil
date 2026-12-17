package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func Space(x context.Context) {
	f := constant.ConfluenceFormat
	c := confluence.NewEnvironment()
	defer c.Close()

	for _, s := range c.MustSpaces(x) {
		console.Line(s.Format(f))
	}
}
