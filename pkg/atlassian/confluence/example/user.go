package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func User(x context.Context) {
	c := confluence.NewEnvironment()
	defer c.Close()
	console.Line(c.MustUser(x).Format(constant.ConfluenceFormat))
}
