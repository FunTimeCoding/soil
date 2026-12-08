package layer

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/vfs/constant"
	"io/fs"
	"os"
	"path/filepath"
)

func writeFile(
	path string,
	content []byte,
) error {
	mode := fs.FileMode(0644)

	if stat, e := os.Stat(path); e == nil {
		mode = stat.Mode().Perm()
	}

	temporary, e := os.CreateTemp(
		filepath.Dir(path),
		join.Empty(
			constant.HiddenPrefix,
			filepath.Base(path),
			constant.TemporaryPattern,
		),
	)

	if e != nil {
		return e
	}

	name := temporary.Name()
	_, f := temporary.Write(content)

	if g := temporary.Close(); f == nil {
		f = g
	}

	if f == nil {
		f = os.Chmod(name, mode)
	}

	if f == nil {
		f = os.Rename(name, path)
	}

	if f != nil {
		if g := os.Remove(name); g != nil {
			f = errors.Join(f, g)
		}
	}

	return f
}
