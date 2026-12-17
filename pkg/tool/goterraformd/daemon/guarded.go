package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/provision/face"
	"github.com/funtimecoding/soil/pkg/provision/face/downstream_function"
	"github.com/funtimecoding/soil/pkg/provision/types/change"
)

func guarded(
	c face.Client,
	g *peer.Guard,
) downstream_function.DownstreamFunction {
	return func(
		x context.Context,
		v *change.Change,
	) error {
		return g.Write(
			x,
			func(y context.Context) error {
				return c.PostTrigger(y, v)
			},
		)
	}
}
