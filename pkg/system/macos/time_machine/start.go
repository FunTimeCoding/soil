package time_machine

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func start(
	x context.Context,
	arguments ...string,
) (string, error) {
	r := run.New().NoPanic()
	output := r.Start(x, arguments...)

	return output, r.Error
}
