package scan

import (
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/virtual_file_system"
	"github.com/funtimecoding/soil/pkg/tool/goaudit/constant"
	"path/filepath"
)

func (s *Service) checkGuardBattery(
	v *virtual_file_system.System,
	path string,
) {
	if !s.guarded() {
		return
	}

	if v.Has(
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
