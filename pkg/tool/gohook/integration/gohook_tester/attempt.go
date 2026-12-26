package gohook_tester

import (
	"context"
	gitConstant "github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/run"
	"os"
)

func Attempt(
	x context.Context,
	directory string,
	environment map[string]string,
	arguments ...string,
) *run.Run {
	r := run.New()
	r.Panic = false
	r.Directory = directory
	r.Environment(
		systemConstant.PathEnvironment,
		join.Empty(
			binaryDirectory(),
			string(os.PathListSeparator),
			os.Getenv(systemConstant.PathEnvironment),
		),
	)

	for k, v := range environment {
		r.Environment(k, v)
	}

	r.Start(
		x,
		append([]string{gitConstant.Command}, arguments...)...)

	return r
}
