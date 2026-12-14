package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/open_api"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
)

func versionedPathConcerns(
	v fs.FS,
	path string,
) []*concern.Concern {
	file := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, file) {
		return nil
	}

	var s open_api.Spec

	if yaml.Unmarshal(vfs.Read(v, file), &s) != nil {
		return nil
	}

	var result []*concern.Concern

	for _, route := range slices.Sorted(maps.Keys(s.Paths)) {
		if !constant.VersionedPathPattern.MatchString(route) {
			continue
		}

		result = append(
			result,
			concern.NewPackage(
				constant.VersionedPathKey,
				fmt.Sprintf(
					"versioned API path %s - paths are unversioned (/api/...), break and roll forward",
					route,
				),
				path,
			),
		)
	}

	return result
}
