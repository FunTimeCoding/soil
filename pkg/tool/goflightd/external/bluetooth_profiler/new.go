package bluetooth_profiler

import "context"

func New(command func(x context.Context, s ...string) (string, error)) *Profiler {
	return &Profiler{command: command}
}
