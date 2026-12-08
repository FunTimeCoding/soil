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
	for line := range strings.SplitSeq(vfs.ReadString(v, path), "\n") {
		if after, okay := strings.CutPrefix(line, "package "); okay {
			return after
		}
	}

	return ""
}
