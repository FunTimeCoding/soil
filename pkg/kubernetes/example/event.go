package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/client"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
)

func Event(x context.Context) {
	k := client.NewEnvironment()
	f := constant.Format

	for _, n := range k.MustEventsSimple(x, false, true) {
		console.Line(n.Format(f))
	}
}
