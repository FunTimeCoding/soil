package build

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func archivedName(
	name string,
	systemArchitecture string,
) string {
	if systemArchitecture == systemConstant.WindowsAMD64 {
		return join.Empty(name, systemConstant.WindowsProgramExtension)
	}

	return name
}
