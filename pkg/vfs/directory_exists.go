package vfs

import "io/fs"

func DirectoryExists(
	system fs.FS,
	name string,
) bool {
	stat, e := fs.Stat(system, name)

	return e == nil && stat.IsDir()
}
