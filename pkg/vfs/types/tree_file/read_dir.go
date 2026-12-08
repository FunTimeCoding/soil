package tree_file

import (
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io"
	"io/fs"
)

func (f *File) ReadDir(n int) ([]fs.DirEntry, error) {
	if !f.stat.IsDir() {
		return nil, &fs.PathError{
			Op:   constant.OperationReadDirectory,
			Path: f.name,
			Err:  fs.ErrInvalid,
		}
	}

	remaining := f.entries[f.offset:]

	if n <= 0 {
		f.offset = len(f.entries)

		return remaining, nil
	}

	if len(remaining) == 0 {
		return nil, io.EOF
	}

	if n > len(remaining) {
		n = len(remaining)
	}

	f.offset += n

	return remaining[:n], nil
}
