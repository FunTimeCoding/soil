package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/scan/strict_server"
	"github.com/funtimecoding/soil/pkg/vfs"
	"go.yaml.in/yaml/v4"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkStrictServer(
	v fs.FS,
	path string,
) {
	specFile := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, specFile) {
		return
	}

	configurationFile := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"config.yaml",
	)

	if !vfs.Exists(v, configurationFile) {
		s.addConcern(
			constant.MissingStrictServerKey,
			constant.MissingStrictServerText,
			path,
		)

		return
	}

	var c strict_server.Configuration

	if yaml.Unmarshal(vfs.Read(v, configurationFile), &c) != nil {
		s.addConcern(
			constant.MissingStrictServerKey,
			constant.MissingStrictServerText,
			path,
		)

		return
	}

	if !c.Generate.StrictServer {
		s.addConcern(
			constant.MissingStrictServerKey,
			constant.MissingStrictServerText,
			path,
		)
	}
}
