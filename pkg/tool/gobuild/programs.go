package gobuild

import (
	buildConstant "github.com/funtimecoding/soil/pkg/build/constant"
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"path/filepath"
)

func programs(directory string) []string {
	var result []string

	for _, n := range system.Directories(
		filepath.Join(directory, systemConstant.CommandPath),
	) {
		if n != buildConstant.ExamplePath {
			result = append(result, n)
		}
	}

	return result
}
