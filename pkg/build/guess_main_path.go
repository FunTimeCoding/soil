package build

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"path/filepath"
)

func GuessMainPath(
	directory string,
	name string,
) string {
	s := join.Relative(systemConstant.CommandPath, name, soil.MainFile)

	if system.FileExists(filepath.Join(directory, s)) {
		return s
	}

	return ""
}
