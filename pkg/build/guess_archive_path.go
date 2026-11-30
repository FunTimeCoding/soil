package build

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func GuessArchivePath(
	directory string,
	name string,
	systemArchitecture string,
) string {
	if s := filepath.Join(
		directory,
		systemConstant.Temporary,
		fmt.Sprintf("%s-%s.zip", name, systemArchitecture),
	); system.FileExists(s) {
		return s
	}

	return ""
}
