package scan

import (
	soil "github.com/funtimecoding/soil/pkg/constant"
	"github.com/funtimecoding/soil/pkg/parse"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
	"strings"
)

func (s *Service) checkServerPatterns(
	v fs.FS,
	path string,
) {
	if !s.Generated || !s.Server {
		return
	}

	serverPath := filepath.Join(path, constant.ServerDirectory)
	wraps := false

	for _, name := range vfs.MustNames(v, serverPath) {
		if !strings.HasSuffix(name, soil.GoExtension) {
			continue
		}

		if strings.HasSuffix(name, soil.TestSuffix) {
			continue
		}

		filePath := filepath.Join(serverPath, name)
		content := vfs.ReadString(v, filePath)
		f, _, e := parse.Source(name, content)

		if e != nil {
			continue
		}

		s.checkNilNilReturn(f, filePath)
		s.checkHttpError(f, filePath)

		if _, found := parse.ImportName(f, constant.DetailErrorImport); found {
			wraps = true
		}
	}

	s.checkServerAnswerMessage(v, path)

	if wraps {
		s.checkServerCaptureDetail(v, path)
	}
}
