package layer_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
)

func (t *Tree) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(
			constant.OperationReadDirectory,
			name,
			fs.ErrInvalid,
		)
	}

	result, e := t.layer.ReadDirectory(t.absolute(name))

	if e != nil {
		return nil, pathError(constant.OperationReadDirectory, name, e)
	}

	return result, nil
}
