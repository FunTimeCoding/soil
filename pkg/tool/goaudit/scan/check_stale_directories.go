package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkStaleDirectories(
	v fs.FS,
	path string,
) {
	if vfs.DirectoryExists(v, filepath.Join(path, "route")) {
		s.addConcern(constant.StaleRouteKey, constant.StaleRouteText, path)
	}

	if vfs.DirectoryExists(v, filepath.Join(path, constant.ToolDirectory)) {
		s.addConcern(constant.StaleToolKey, constant.StaleToolText, path)
	}

	if vfs.DirectoryExists(v, filepath.Join(path, "toolset")) {
		s.addConcern(constant.StaleToolsetKey, constant.StaleToolsetText, path)
	}

	if vfs.DirectoryExists(v, filepath.Join(path, "poller")) {
		s.addConcern(constant.StalePollerKey, constant.StalePollerText, path)
	}
}
