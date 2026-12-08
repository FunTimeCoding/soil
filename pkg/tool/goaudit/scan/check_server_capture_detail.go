package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkServerCaptureDetail(
	v fs.FS,
	path string,
) {
	if vfs.Exists(v, filepath.Join(path, "server", "capture_detail.go")) {
		return
	}

	s.addConcern(
		constant.MissingCaptureDetailKey,
		constant.MissingCaptureDetailText,
		path,
	)
}
