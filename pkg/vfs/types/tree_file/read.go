package tree_file

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
)

func (f *File) Read(b []byte) (int, error) {
	if f.content == nil {
		return 0, &fs.PathError{
			Op:   constant.OperationRead,
			Path: f.name,
			Err:  fs.ErrInvalid,
		}
	}

	return f.content.Read(b)
}
