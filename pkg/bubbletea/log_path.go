package bubbletea

import (
	"github.com/funtimecoding/soil/pkg/bubbletea/constant"
	soilRuntime "github.com/funtimecoding/soil/pkg/runtime"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/join"
	"path/filepath"
	"runtime"
)

func LogPath(
	home string,
	directory string,
) string {
	if !soilRuntime.RunningFromBinary() {
		return filepath.Join(
			directory,
			systemConstant.Temporary,
			constant.LogFile,
		)
	}

	switch runtime.GOOS {
	case systemConstant.Darwin:
		return system.HomePath(
			home,
			systemConstant.DarwinLibrary,
			systemConstant.DarwinLogs,
			constant.LogFile,
		)
	case systemConstant.Linux:
		return join.Absolute(systemConstant.Temporary, constant.LogFile)
	default:
		return filepath.Join(directory, constant.LogFile)
	}
}
