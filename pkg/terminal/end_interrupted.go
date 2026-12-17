package terminal

import (
	"github.com/funtimecoding/soil/pkg/errors"
	interruptConstant "github.com/funtimecoding/soil/pkg/interrupt/constant"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
	"slices"
)

func (t *Terminal) endInterrupted(a []any) bool {
	if !slices.ContainsFunc(a, errors.Interrupted) {
		return false
	}

	t.end(telemetryConstant.Interrupted, interruptConstant.ExitCode)

	return true
}
