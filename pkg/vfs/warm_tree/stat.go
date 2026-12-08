package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"github.com/funtimecoding/soil/pkg/vfs/types/named_entry"
	"io/fs"
	"path"
)

func (t *Tree) Stat(name string) (fs.FileInfo, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(constant.OperationStat, name, fs.ErrInvalid)
	}

	e, found := t.Entry(name)

	if !found {
		return nil, pathError(constant.OperationStat, name, fs.ErrNotExist)
	}

	return named_entry.New(path.Base(name), e), nil
}
