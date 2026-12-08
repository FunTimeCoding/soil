package layer_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
)

func (t *Tree) Stat(name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(constant.OperationStat, name, fs.ErrInvalid)
	}

	result, e := t.layer.Stat(t.absolute(name))

	if e != nil {
		return nil, pathError(constant.OperationStat, name, e)
	}

	return result, nil
}
