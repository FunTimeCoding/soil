package peer

import "context"

func (g *Guard) Write(
	x context.Context,
	call func(context.Context) error,
) error {
	return g.Attempt(context.WithoutCancel(x), call)
}
