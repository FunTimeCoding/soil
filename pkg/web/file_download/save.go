package file_download

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"os"
	"path/filepath"
)

func Save(
	base string,
	name string,
	write func(io.Writer) (int64, error),
) (int64, error) {
	if e := os.MkdirAll(base, 0o755); e != nil {
		return 0, e
	}

	root, e := os.OpenRoot(base)

	if e != nil {
		return 0, e
	}

	defer errors.LogClose(root)

	if f := root.MkdirAll(filepath.Dir(name), 0o755); f != nil {
		return 0, f
	}

	partial := join.Empty(name, constant.DownloadPartialSuffix)
	file, g := root.Create(partial)

	if g != nil {
		return 0, g
	}

	result, h := write(file)

	if h != nil {
		errors.LogClose(file)
		errors.LogOnError(root.Remove(partial))

		return result, h
	}

	if i := file.Close(); i != nil {
		errors.LogOnError(root.Remove(partial))

		return result, i
	}

	if j := root.Rename(partial, name); j != nil {
		errors.LogOnError(root.Remove(partial))

		return result, j
	}

	return result, nil
}
