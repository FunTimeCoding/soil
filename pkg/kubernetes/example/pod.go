package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/cluster_set"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
)

func Pod(x context.Context) {
	k := cluster_set.NewEnvironment()
	f := constant.Format

	for _, n := range k.MustPods(x, nil) {
		console.Line(n.Format(f))
	}
}
