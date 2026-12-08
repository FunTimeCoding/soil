package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"io/fs"
	"path"
	"strings"
)

func sourceFiles(
	v fs.FS,
	directory string,
) []string {
	entries, e := fs.ReadDir(v, directory)

	if e != nil {
		return nil
	}

	var result []string

	for _, entry := range entries {
		f := path.Join(directory, entry.Name())

		if entry.IsDir() ||
			!strings.HasSuffix(f, soil.GoExtension) ||
			strings.HasSuffix(f, soil.TestSuffix) ||
			source.IsTestdataPath(f) {
			continue
		}

		result = append(result, f)
	}

	return result
}
