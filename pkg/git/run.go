package git

import (
	"github.com/funtimecoding/soil/pkg/git/constant"
	"github.com/funtimecoding/soil/pkg/system"
)

func Run(
	directory string,
	s ...string,
) string {
	return system.RunDirectory(
		directory,
		append([]string{constant.Command}, s...)...,
	)
}
