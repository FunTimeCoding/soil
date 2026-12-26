package example

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/kubernetes/cluster_set"
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
)

func Namespace(x context.Context) {
	k := cluster_set.NewEnvironment()
	f := constant.Format

	for _, n := range k.MustNamespaces(x, nil) {
		console.Line(n.Format(f))
	}
}
