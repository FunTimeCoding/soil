package apply_runner

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func (r *Runner) terraform(
	x context.Context,
	directory string,
	arguments ...string,
) *run.Run {
	result := r.newRun().NoPanic()
	result.Directory = directory
	result.Start(x, arguments...)

	return result
}
