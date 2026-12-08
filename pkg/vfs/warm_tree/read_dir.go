package warm_tree

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"github.com/funtimecoding/soil/pkg/vfs/types/named_entry"
	"io/fs"
	"path"
)

func (t *Tree) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, pathError(
			constant.OperationReadDirectory,
			name,
			fs.ErrInvalid,
		)
	}

	entries, children := t.state()
	e, found := entries[name]

	if !found {
		return nil, pathError(
			constant.OperationReadDirectory,
			name,
			fs.ErrNotExist,
		)
	}

	if !e.Directory {
		return nil, pathError(
			constant.OperationReadDirectory,
			name,
			fs.ErrInvalid,
		)
	}

	var result []fs.DirEntry

	for _, child := range children[name] {
		result = append(
			result,
			fs.FileInfoToDirEntry(
				named_entry.New(child, entries[path.Join(name, child)]),
			),
		)
	}

	return result, nil
}
