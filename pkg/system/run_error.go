package system

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func RunError(x context.Context, s ...string) (string, error) {
	r := run.New().NoPanic()
	r.Start(x, s...)

	return r.OutputString, r.Error
}
