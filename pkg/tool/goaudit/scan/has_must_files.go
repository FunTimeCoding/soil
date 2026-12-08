package scan

import (
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"strings"
)

func hasMustFiles(
	v fs.FS,
	path string,
) bool {
	for _, name := range vfs.MustNames(v, path) {
		if strings.HasPrefix(name, "must_") {
			return true
		}
	}

	return false
}
