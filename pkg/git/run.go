package git

import (
	"context"
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Run(
	x context.Context,
	directory string,
	s ...string,
) string {
	return system.RunDirectory(
		x,
		directory,
		append([]string{constant.Command}, s...)...,
	)
}
