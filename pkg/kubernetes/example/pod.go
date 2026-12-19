package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
)

func Pod(x context.Context) {
	k := client.NewEnvironment()
	f := constant.Format

	for _, n := range k.MustPods(x, nil) {
		console.Line(n.Format(f))
	}
}
