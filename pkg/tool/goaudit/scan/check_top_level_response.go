package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkTopLevelResponse(
	v fs.FS,
	path string,
) {
	if !vfs.DirectoryExists(v, filepath.Join(path, "response")) {
		return
	}

	if !s.ModelContext && !s.Server {
		s.addConcern(
			constant.TopLevelResponseOrphanKey,
			constant.TopLevelResponseOrphanText,
			path,
		)
	}

	if s.ModelContext && !s.Convert &&
		!vfs.DirectoryExists(v, filepath.Join(path, constant.ServerDirectory)) {
		s.addConcern(
			constant.TopLevelResponseModelContextKey,
			constant.TopLevelResponseModelContextText,
			path,
		)
	}
}
