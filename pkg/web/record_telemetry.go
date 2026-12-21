package web

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	telemetryConstant "github.com/funtimecoding/soil/pkg/telemetry/constant"
	"github.com/funtimecoding/soil/pkg/telemetry/record"
)

func RecordTelemetry(
	x context.Context,
	c face.Recorder,
	operation string,
	e error,
) {
	outcome := telemetryConstant.Success

	if e != nil {
		outcome = telemetryConstant.Error
	}

	c.Record(
		x,
		record.NewBaseline(
			operation,
			telemetryConstant.WebService,
			telemetryConstant.User,
			outcome,
		),
	)
}
