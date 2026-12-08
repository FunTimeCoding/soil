package lint

import (
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"strings"
)

func packageNameOf(
	v fs.FS,
	path string,
) string {
	for _, line := range strings.Split(vfs.ReadString(v, path), "\n") {
		if strings.HasPrefix(line, "package ") {
			return strings.TrimPrefix(line, "package ")
		}
	}

	return ""
}
