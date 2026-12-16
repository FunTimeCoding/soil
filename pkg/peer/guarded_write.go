package peer

import "context"

func GuardedWrite[T any](
	x context.Context,
	g *Guard,
	call func(context.Context) (T, error),
) (T, error) {
	return Guarded(context.WithoutCancel(x), g, call)
}
