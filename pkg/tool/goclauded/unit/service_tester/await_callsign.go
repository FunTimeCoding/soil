package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"time"
)

func (o *Tester) AwaitCallsign(
	x context.Context,
	sessionIdentifier string,
	since time.Time,
	hold time.Duration,
) string {
	callsign, e := o.Message.AwaitCallsign(
		stopping.WithDone(x, o.stop),
		sessionIdentifier,
		since,
		hold,
	)
	assert.NoError(o.t, e)

	return callsign
}
