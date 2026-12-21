package bluetooth_profiler

import "context"

type Profiler struct {
	command func(x context.Context, s ...string) (string, error)
}
