package scan

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/source"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

func ClientConstants(v fs.FS) []*concern.Concern {
	directories := make(map[string]bool)

	for _, path := range vfs.Files(v) {
		segments := strings.Split(path, "/")

		if source.IsTestdataPath(path) || len(segments) < 2 {
			continue
		}

		if segments[len(segments)-2] == constant.ConstantDirectory {
			directories[filepath.Dir(path)] = true
		}
	}

	var result []*concern.Concern

	for _, directory := range slices.Sorted(maps.Keys(directories)) {
		result = append(result, clientConstantConcerns(v, directory)...)
	}

	return result
}
