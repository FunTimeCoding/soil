package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func hasEntityPackages(
	v fs.FS,
	path string,
) bool {
	for _, n := range vfs.MustNames(v, path) {
		if n == "basic" ||
			n == constant.ConstantDirectory ||
			n == "example" ||
			n == "check" ||
			n == "response" {
			continue
		}

		c := filepath.Join(path, n)

		if !vfs.DirectoryExists(v, c) {
			continue
		}

		if vfs.Exists(v, filepath.Join(c, fmt.Sprintf("%s.go", n))) {
			return true
		}
	}

	return false
}
