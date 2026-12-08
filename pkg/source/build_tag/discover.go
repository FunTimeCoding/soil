package build_tag

import "io/fs"

func Discover(system fs.FS) []string {
	return Union(Files(system))
}
