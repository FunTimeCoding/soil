package interrupt

import "context"

func RunDaemon(f func(context.Context)) {
	x, stop := DaemonContext()
	defer stop()
	f(x)
}
