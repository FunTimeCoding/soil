package scan

import (
	"github.com/funtimecoding/soil/pkg/parse"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go/ast"
	"io/fs"
)

func parseWebFile(
	v fs.FS,
	path string,
) *ast.File {
	if !vfs.Exists(v, path) {
		return nil
	}

	f, _, e := parse.Source(path, vfs.ReadString(v, path))

	if e != nil {
		return nil
	}

	return f
}
