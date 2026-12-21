package wireless_diagnostics

import (
	"context"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/constant"
)

func (d *Diagnostics) Readings(x context.Context) (map[string]string, error) {
	output, e := d.command(
		x,
		constant.Sudo,
		constant.SudoNonInteract,
		systemConstant.Wdutil,
		systemConstant.WdutilInformation,
	)

	if e != nil {
		return nil, e
	}

	return sectionReadings(output), nil
}
