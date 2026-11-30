package build

import (
	"github.com/funtimecoding/soil/pkg/system"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"strings"
)

func DebianPackages(directory string) []string {
	var result []string

	for _, d := range system.Files(directory) {
		if !strings.HasSuffix(d, systemConstant.DebianPackageExtension) {
			continue
		}

		result = append(result, d)
	}

	return result
}
