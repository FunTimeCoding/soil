package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/github"
)

func Search(x context.Context) {
	c := github.NewEnvironment()
	defer c.Close()

	if false {
		for _, r := range c.MustSearchRepository(x, "user:%s", c.MustUser(x).Name) {
			console.Format("Repository: %s\n", r.Name)
		}
	}

	if true {
		for _, r := range c.MustActionRepository(x) {
			console.Format("Code: %+v\n", *r.Raw.Name)
		}
	}
}
