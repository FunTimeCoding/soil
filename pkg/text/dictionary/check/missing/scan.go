package missing

import (
	"github.com/funtimecoding/soil/pkg/text/constant"
	"github.com/funtimecoding/soil/pkg/text/dictionary"
	"github.com/funtimecoding/soil/pkg/vfs/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"path"
)

func Scan(
	t *warm_tree.Tree,
	usage map[string]*dictionary.WordUsage,
) int {
	result := 0
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			return !constant.DictionarySkip[path.Base(relative)]
		},
		func(
			relative string,
			_ *tree_entry.Entry,
		) {
			if !dictionary.IncludeFile(path.Base(relative)) {
				return
			}

			if b, present := t.Content(relative); present {
				dictionary.ScanContent(string(b), usage)
				result++
			}
		},
	)

	return result
}
