package scan

import (
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkMissingDaemon(
	v fs.FS,
	path string,
) {
	f := parseWebFile(v, filepath.Join(path, "run.go"))

	if f == nil || !callsPackage(f, constant.LifecyclePackage) {
		return
	}

	s.addConcern(constant.MissingDaemonKey, constant.MissingDaemonText, path)
}
