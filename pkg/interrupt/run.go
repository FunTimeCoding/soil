package interrupt

import "context"

func Run(f func(context.Context)) {
	x, stop := Context()
	defer stop()
	f(x)
}
