package vfs

import "io/fs"

func ReadString(
	system fs.FS,
	name string,
) string {
	return string(Read(system, name))
}
