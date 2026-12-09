package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func Search() {
	c := confluence.NewEnvironment()
	defer c.Close()
	x := context.Background()
	f := constant.ConfluenceDense

	if true {
		for _, r := range c.MustSearch(x, "space=%s", c.DefaultSpace()) {
			console.Line(r.Format(f))
		}
	}

	if false {
		c.MustSearch(x, "favorite=currentUser()")
		c.MustSearch(x, `label IN ("ExampleLabel")`)
		c.MustSearch(x, "creator IN (currentUser())")
		c.MustSearch(x, "creator=currentUser()")
		c.MustSearch(x, "creator=currentUser()")
		c.MustSearch(x, "space=EXAMPLE")
		c.MustSearch(x, "space=EXAMPLE")
		c.MustSearch(x, "watcher=currentUser()")
	}
}
