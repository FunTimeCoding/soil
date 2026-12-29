package symbol

import (
	"github.com/funtimecoding/soil/pkg/source/index"
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"
)

func coveredAdditions(
	snapshot *index.Snapshot,
	additions []*addition.Parameter,
) []*addition.Parameter {
	var result []*addition.Parameter

	for _, a := range additions {
		if snapshot.Covers(a.PackagePath) {
			result = append(result, a)
		}
	}

	return result
}
