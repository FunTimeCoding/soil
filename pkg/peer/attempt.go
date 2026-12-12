package peer

import "context"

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
