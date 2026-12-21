package instrument

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry"
)

type Instrument struct {
	reporter *reporter.Reporter
	recorder *telemetry.Client
	logger   *logger.Logger
	command  string
	context  context.Context
}
