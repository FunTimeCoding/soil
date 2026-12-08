package vfs

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"io/fs"
)

func Files(system fs.FS) []string {
	return FilesBeneath(system, soil.CurrentDirectory)
}
