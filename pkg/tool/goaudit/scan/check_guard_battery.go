package scan

import (
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"github.com/funtimecoding/soil/pkg/vfs"
	"io/fs"
	"path/filepath"
)

func (s *Service) checkGuardBattery(
	v fs.FS,
	path string,
) {
	if !s.guarded() {
		return
	}

	if vfs.Exists(
		v,
		filepath.Join(
			path,
			systemConstant.UnitPath,
			constant.GuardTestFile,
		),
	) {
		return
	}

	s.addConcern(
		constant.MissingGuardTestKey,
		constant.MissingGuardTestText,
		path,
	)
}
