package instrument

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/telemetry"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
)

func NewOptionalCommandLine(i *identity.Tool) *Instrument {
	return &Instrument{
		reporter: reporter.NewOptional(i.Name()).Start(),
		recorder: telemetry.NewEnvironment().WithTimeout(
			telemetryConstant.CommandLineTimeout,
		),
	}
}
