package scan

import (
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/open_api"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"path/filepath"
)

func unsharedErrorConcern(
	v fs.FS,
	path string,
) *concern.Concern {
	file := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, file) {
		return nil
	}

	var s open_api.ErrorSpec

	if yaml.Unmarshal(vfs.Read(v, file), &s) != nil {
		return nil
	}

	schema, okay := s.Components.Schemas["Error"].(map[string]any)

	if !okay || sharesError(schema) {
		return nil
	}

	return concern.NewPackage(
		constant.UnsharedErrorSchemaKey,
		constant.UnsharedErrorSchemaText,
		path,
	)
}
