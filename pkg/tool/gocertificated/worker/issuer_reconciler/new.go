package issuer_reconciler

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/operation_clock"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"time"
)

func New(
	reconcile func(context.Context) error,
	interval time.Duration,
	l *logger.Logger,
	r face.Reporter,
) *Reconciler {
	return &Reconciler{
		clock: operation_clock.New(
			constant.IssuerPollClock,
			func(x context.Context) []error {
				if e := reconcile(x); e != nil {
					return []error{e}
				}

				return nil
			},
			l,
			r,
			interval,
		),
	}
}
