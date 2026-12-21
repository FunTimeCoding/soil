package instrument

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
)

func NewCommandLine(x context.Context, i *identity.Tool) *Instrument {
	return &Instrument{
		reporter: reporter.New(i.Name()).Start(),
		recorder: telemetry.NewEnvironment(
			stall_client.WithTimeout(telemetryConstant.CommandLineTimeout),
		),
		logger:  logger.New(x),
		context: x,
	}
}
