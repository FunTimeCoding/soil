package scan

import (
	goModConstant "github.com/funtimecoding/soil/pkg/go_mod/constant"
	"github.com/funtimecoding/soil/pkg/source"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/vfs/types/pruned_tree"
	"github.com/funtimecoding/soil/pkg/vfs/warm_tree"
	"io/fs"
	"path"
)

func Tree(t *warm_tree.Tree) fs.FS {
	return pruned_tree.New(
		t,
		func(directory string) bool {
			name := path.Base(directory)

			return source.IsExcludedDirectory(name) ||
				name == systemConstant.Temporary ||
				t.IsFile(path.Join(directory, goModConstant.ModFile))
		},
	)
}
