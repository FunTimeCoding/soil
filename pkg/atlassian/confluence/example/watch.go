package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/atlassian/confluence"
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/console"
)

func Watch() {
	c := confluence.NewEnvironment()
	defer c.Close()
	x := context.Background()
	f := constant.ConfluenceDense
	console.Line("Watch")

	for _, p := range c.MustWatched(x) {
		console.Line(p.Format(f))
	}

	console.Line("Favorite")

	for _, p := range c.MustFavorites(x) {
		console.Line(p.Format(f))
	}
}
