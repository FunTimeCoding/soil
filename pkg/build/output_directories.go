package build

import (
	"github.com/funtimecoding/soil/pkg/strings/contains"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func OutputDirectories(directory string) []string {
	base := filepath.Join(directory, systemConstant.Temporary)
	var result []string

	for _, d := range system.Subdirectories(base) {
		if !contains.Any(
			systemConstant.SystemArchitectures,
			system.Subdirectories(filepath.Join(base, d)),
		) {
			continue
		}

		result = append(result, d)
	}

	return result
}
