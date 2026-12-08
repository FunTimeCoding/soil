package scan

import (
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func subServices(
	v fs.FS,
	directory string,
) []string {
	var result []string

	for _, name := range vfs.MustNames(v, directory) {
		child := filepath.Join(directory, name)

		for _, path := range sourceFiles(v, child) {
			if f := parseWebFile(v, path); f != nil && declaresService(f) {
				result = append(result, name)

				break
			}
		}
	}

	return result
}
