package commit

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/service/workspace/view"
	"slices"
)

func (s *Service) reaching(
	v *view.View,
	directory string,
	packagePaths []string,
) []string {
	var result []string

	if len(packagePaths) == 0 {
		return nil
	}

	for _, other := range s.inventory.Replacing(directory) {
		snapshot := v.Snapshot(other)

		if slices.ContainsFunc(packagePaths, snapshot.Reaches) {
			result = append(result, other)
		}
	}

	return result
}
