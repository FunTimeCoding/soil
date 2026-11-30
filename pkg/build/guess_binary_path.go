package build

import (
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func GuessBinaryPath(
	directory string,
	name string,
	systemArchitecture string,
) string {
	if s := filepath.Join(
		directory,
		systemConstant.Temporary,
		name,
		systemArchitecture,
		name,
	); system.FileExists(s) {
		return s
	}

	return ""
}
