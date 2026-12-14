package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/open_api"
	"github.com/funtimecoding/soil/pkg/vfs"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

func (s *Service) checkRootRoutes(
	v fs.FS,
	path string,
) {
	file := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, file) {
		return
	}

	var spec open_api.Spec

	if yaml.Unmarshal(vfs.Read(v, file), &spec) != nil {
		return
	}

	var roots []string

	for _, route := range slices.Sorted(maps.Keys(spec.Paths)) {
		if !strings.HasPrefix(route, webConstant.InterfacePath) {
			roots = append(roots, route)
		}
	}

	if len(roots) == 0 {
		return
	}

	patterns := mountPatterns(v, path, pathConstants(v, path))

	for _, route := range roots {
		if !coveredRoute(patterns, route) {
			s.addConcern(
				constant.RootRouteKey,
				fmt.Sprintf(
					"spec path %s is outside /api/ and no mount pattern covers it",
					route,
				),
				path,
			)
		}
	}
}
