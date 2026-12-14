package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func (s *Service) checkServerAnswerMessage(
	v fs.FS,
	path string,
) {
	specPath := filepath.Join(
		path,
		constant.GeneratedDirectory,
		constant.ServerDirectory,
		"openapi.yaml",
	)

	if !vfs.Exists(v, specPath) {
		return
	}

	content := vfs.ReadString(v, specPath)

	if !strings.Contains(content, "\"500\"") {
		return
	}

	server := filepath.Join(path, constant.ServerDirectory)

	if vfs.Exists(v, filepath.Join(server, constant.AnswerMessageFile)) {
		return
	}

	if !hasReporterField(v, server) {
		return
	}

	s.addConcern(
		constant.MissingServerAnswerMessageKey,
		constant.MissingServerAnswerMessageText,
		path,
	)
}
