package mirror

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/go-git/go-git/v5/plumbing/filemode"
	"github.com/go-git/go-git/v5/plumbing/object"
	"io"
	"os"
	"path/filepath"
)

func write(
	target string,
	o *object.File,
) error {
	if o.Mode == filemode.Symlink {
		return nil
	}

	path := filepath.Join(target, o.Name)

	if e := os.MkdirAll(filepath.Dir(path), 0o700); e != nil {
		return e
	}

	reader, f := o.Reader()

	if f != nil {
		return f
	}

	defer errors.PanicClose(reader)
	file, g := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)

	if g != nil {
		return g
	}

	defer errors.PanicClose(file)
	_, h := io.Copy(file, reader)

	return h
}
