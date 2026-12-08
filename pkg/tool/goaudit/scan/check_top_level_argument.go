package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkTopLevelArgument(
	v fs.FS,
	path string,
) {
	if vfs.DirectoryExists(v, filepath.Join(path, "argument")) {
		s.addConcern(
			constant.TopLevelArgumentKey,
			constant.TopLevelArgumentText,
			path,
		)
	}
}
