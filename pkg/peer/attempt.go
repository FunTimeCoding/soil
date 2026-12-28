package peer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/absent"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
)

func (g *Guard) Attempt(
	x context.Context,
	call func(context.Context) error,
) error {
	trial, e := g.admit()

	if e != nil {
		g.count(e)

		return e
	}

	returned := false
	defer func() {
		if !returned {
			g.abandon(trial)
		}
	}()
	started := g.clock()
	f := call(x)
	returned = true

	if observe := g.observe.Load(); observe != nil {
		(*observe)(g.clock().Sub(started))
	}

	if x.Err() != nil {
		g.abandon(trial)

		if f == nil {
			return nil
		}

		return caller_left.New(f)
	}

	if f = g.outages.Attribute(g.name, f); suspended.Is(f) {
		g.abandon(trial)
		g.count(f)

		return f
	}

	crossed, refused := g.settle(trial, f)

	if crossed != nil {
		g.logger.Plain("%s", crossed)
	}

	if absent.Is(f) {
		g.count(f)

		return unavailable.Format("%s", f)
	}

	if h := g.Unavailable(); h != nil {
		g.awaken()
		g.count(h)

		return h
	}

	g.count(refused)

	return refused
}
