package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func (s *Service) checkServerCaptureFail(
	v fs.FS,
	path string,
) {
	specPath := filepath.Join(path, "generated", "server", "openapi.yaml")

	if !vfs.Exists(v, specPath) {
		return
	}

	content := vfs.ReadString(v, specPath)

	if !strings.Contains(content, "\"500\"") {
		return
	}

	server := filepath.Join(path, "server")

	if vfs.Exists(v, filepath.Join(server, constant.CaptureFile)) ||
		vfs.Exists(v, filepath.Join(server, constant.AnswerMessageFile)) {
		return
	}

	if !hasReporterField(v, server) {
		return
	}

	s.addConcern(
		constant.MissingServerCaptureFailKey,
		constant.MissingServerCaptureFailText,
		path,
	)
}
