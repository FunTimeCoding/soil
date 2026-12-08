package pruned_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
)

func (t *Tree) Stat(name string) (fs.FileInfo, error) {
	stat, e := fs.Stat(t.base, name)

	if e != nil {
		return nil, e
	}

	if t.hidden(name, stat.IsDir()) {
		return nil, &fs.PathError{
			Op:   constant.OperationStat,
			Path: name,
			Err:  fs.ErrNotExist,
		}
	}

	return stat, nil
}
