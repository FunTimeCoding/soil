package lint

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/lint/option"
	"github.com/funtimecoding/soil/pkg/lint/repository"
	"github.com/funtimecoding/soil/pkg/source/types/tree_entry"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/system/virtual_file_system"
	"path"
	"path/filepath"
)

func Walk(
	root string,
	o *option.Lint,
) (*repository.Repository, []string) {
	t := o.Trees.Tree(root)
	v := virtual_file_system.New()
	var empty []string
	var nested []string
	directories := map[string]bool{soil.CurrentDirectory: true}
	t.Visit(
		func(
			relative string,
			e *tree_entry.Entry,
		) bool {
			if e.Linked {
				directories[relative] = true

				return false
			}

			if t.IsFile(path.Join(relative, goModConstant.ModFile)) {
				nested = append(nested, relative)

				return false
			}

			directories[relative] = true

			if !o.Skipped(relative) &&
				len(t.Children(relative)) == 0 &&
				system.IsEmptyDirectory(filepath.Join(root, relative)) {
				empty = append(empty, relative)
			}

			return true
		},
		func(
			relative string,
			e *tree_entry.Entry,
		) {
			if o.Metadata || o.Skipped(path.Dir(relative)) {
				v.AddMetadata(relative, e.Size, e.Modified)

				return
			}

			if b, present := t.Content(relative); present {
				v.AddFile(relative, b, e.Modified)
			}
		},
	)
	result := repository.NewWithForest(root, v, o.Trees)
	result.NestedModules = nested
	result.Directories = directories

	return result, empty
}
