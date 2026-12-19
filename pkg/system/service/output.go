package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func output(
	x context.Context,
	name string,
	a ...string,
) string {
	r := run.New()
	r.Panic = false
	r.Start(x, append([]string{name}, a...)...)

	return r.OutputString
}
