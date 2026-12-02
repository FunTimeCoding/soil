package state_tree

import (
	"github.com/funtimecoding/soil/pkg/salt/constant"
	"github.com/funtimecoding/soil/pkg/salt/types/owned_report"
	"strings"
)

func (t *Tree) Owned(names []string) *owned_report.Report {
	set, unknown := t.expanded(names)
	remaining := map[string]bool{}

	for s := range t.states {
		if !set[s] {
			remaining[s] = true
		}
	}

	used := t.usedFiles(remaining)
	files := map[string]bool{}

	for f := range t.files {
		if strings.HasSuffix(f, constant.StateExtension) {
			if f != constant.TopFile && set[stateName(f)] {
				files[f] = true
			}

			continue
		}

		if !used[f] && set[t.homeOwner(f)] {
			files[f] = true
		}
	}

	return owned_report.New(sortedKeys(set), sortedKeys(files), unknown)
}
