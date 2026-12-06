package measure

import (
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
)

func files(
	t *warm_tree.Tree,
	skipped func(string) bool,
) []string {
	var result []string
	ignored := t.IgnoreMatcher()
	kept := func(relative string) bool {
		return !skipped(relative) && !ignored(relative)
	}
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			return kept(relative)
		},
		func(
			relative string,
			_ *tree_entry.Entry,
		) {
			if kept(relative) {
				result = append(result, relative)
			}
		},
	)

	return result
}
