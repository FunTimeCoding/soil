package scan

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/lint/concern"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/open_api"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"path/filepath"
)

func openAPIConcern(
	v fs.FS,
	path string,
	name string,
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

	var s open_api.Spec

	if yaml.Unmarshal(vfs.Read(v, file), &s) != nil {
		return nil
	}

	if s.Header.Title == "" || s.Header.Title == name {
		return nil
	}

	return concern.NewPackage(
		constant.OpenAPIMismatchKey,
		fmt.Sprintf(
			"OpenAPI title %s does not match identity %s",
			s.Header.Title,
			name,
		),
		path,
	)
}
