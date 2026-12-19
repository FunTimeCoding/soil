package peer

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/caller_left"
	"github.com/funtimecoding/soil/pkg/errors/suspended"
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
	f := call(x)
	returned = true

	if x.Err() != nil {
		g.abandon(trial)

		if f == nil {
			return nil
		}

		return caller_left.New(f)
	}

	if f = g.outages.Attribute(f); suspended.Is(f) {
		g.abandon(trial)
		g.count(f)

		return f
	}

	crossed, refused := g.settle(trial, f)

	if crossed != nil {
		g.logger.Plain("%s", crossed)
	}

	if h := g.Unavailable(); h != nil {
		g.awaken()
		g.count(h)

		return h
	}

	g.count(refused)

	return refused
}
