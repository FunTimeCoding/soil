package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkModelContext(
	v fs.FS,
	path string,
) {
	if !s.ModelContext {
		return
	}

	mc := filepath.Join(path, constant.ModelContextDirectory)

	if !vfs.Exists(v, filepath.Join(mc, constant.MountFileName)) {
		s.addConcern(constant.MissingMountKey, constant.MissingMountText, path)
	}

	if !vfs.Exists(v, filepath.Join(mc, constant.AnswerMessageFile)) {
		s.addConcern(
			constant.MissingAnswerMessageKey,
			constant.MissingAnswerMessageText,
			path,
		)
	}

	if vfs.Exists(v, filepath.Join(mc, "nested.go")) {
		s.addConcern(constant.StaleNestedKey, constant.StaleNestedText, path)
	}

	f := parseWebFile(v, filepath.Join(mc, constant.NewFileName))

	if f == nil {
		return
	}

	if callsFunction(f, "", constant.RawServerFunction) {
		s.addConcern(
			constant.RawModelContextServerKey,
			constant.RawModelContextServerText,
			path,
		)

		return
	}

	if !passesName(
		f,
		"",
		constant.RecorderOptionMethod,
		recorderParameters(f),
	) {
		s.addConcern(
			constant.UnrecordedModelContextKey,
			constant.UnrecordedModelContextText,
			path,
		)
	}
}
