package diff_report

import (
	"github.com/funtimecoding/soil/pkg/tool/gosourced/types/entry"
	"slices"
)

func packageDestinations(pairs []*entry.Entry) map[string][]string {
	result := map[string][]string{}

	for _, p := range pairs {
		if !slices.Contains(result[p.Source.Path], p.Target.Path) {
			result[p.Source.Path] = append(result[p.Source.Path], p.Target.Path)
		}
	}

	return result
}
