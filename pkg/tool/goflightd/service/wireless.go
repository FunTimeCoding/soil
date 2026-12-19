package service

import (
	"context"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
)

func (s *Service) wireless(x context.Context) (string, error) {
	return s.command(
		x,
		constant.Sudo,
		constant.SudoNonInteract,
		systemConstant.Wdutil,
		systemConstant.WdutilInformation,
	)
}
