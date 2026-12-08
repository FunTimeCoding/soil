package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"strings"
)

func treeSourceFiles(
	v fs.FS,
	directory string,
) []string {
	var result []string

	for _, f := range vfs.FilesBeneath(v, directory) {
		if f == directory ||
			!strings.HasSuffix(f, soil.GoExtension) ||
			strings.HasSuffix(f, soil.TestSuffix) ||
			source.IsTestdataPath(f) {
			continue
		}

		result = append(result, f)
	}

	return result
}
