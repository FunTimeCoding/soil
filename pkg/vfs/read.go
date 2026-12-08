package vfs

import "io/fs"

func Read(
	system fs.FS,
	name string,
) []byte {
	result, e := fs.ReadFile(system, name)

	if e != nil {
		return nil
	}

	return result
}
