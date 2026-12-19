package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func listing(
	x context.Context,
	name string,
	a ...string,
) (string, error) {
	r := run.New().NoPanic()
	r.Start(x, append([]string{name}, a...)...)

	return r.OutputString, r.Error
}
