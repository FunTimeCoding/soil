package scan

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/source/warm_tree"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/virtual_file_system"
	"path"
)

func Tree(t *warm_tree.Tree) *virtual_file_system.System {
	result := virtual_file_system.New()
	t.Visit(
		func(
			relative string,
			_ *tree_entry.Entry,
		) bool {
			name := path.Base(relative)

			return !source.IsExcludedDirectory(name) &&
				name != systemConstant.Temporary &&
				!t.IsFile(path.Join(relative, goModConstant.ModFile))
		},
		func(
			relative string,
			e *tree_entry.Entry,
		) {
			if b, present := t.Content(relative); present {
				result.AddFile(relative, b, e.Modified)
			}
		},
	)

	return result
}
