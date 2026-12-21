package repository_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
)

func Command(
	x context.Context,
	directory string,
	arguments ...string,
) string {
	r := run.New()
	r.Directory = directory

	return r.Start(
		x,
		append([]string{constant.Command}, arguments...)...)
}
