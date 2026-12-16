package show

import (
	"github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/system/linux/systemd/helper"
)

func Parse(m map[string]string) *Result {
	return &Result{
		LoadState:   m[constant.SystemdLoadStateProperty],
		ActiveState: m[constant.SystemdActiveStateProperty],
		SubState:    m[constant.SystemdSubStateProperty],
		Result:      m[constant.SystemdResultProperty],
		ActiveEnter: helper.ParseTimestamp(
			m[constant.SystemdActiveEnterTimestamp],
		),
		ExecMainStart: helper.ParseTimestamp(
			m[constant.SystemdExecMainStartTimestamp],
		),
		ExecMainExit: helper.ParseTimestamp(
			m[constant.SystemdExecMainExitTimestamp],
		),
	}
}
