package instrument

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter"
	"github.com/funtimecoding/soil/pkg/identity"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry"
)

func New(x context.Context, i *identity.Tool) *Instrument {
	return &Instrument{
		reporter: reporter.New(i.Name()).Start(),
		recorder: telemetry.NewEnvironment(),
		logger:   logger.New(x),
		context:  x,
	}
}
