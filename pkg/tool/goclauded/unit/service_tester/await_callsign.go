package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"time"
)

func (o *Tester) AwaitCallsign(
	x context.Context,
	sessionIdentifier string,
	since time.Time,
	hold time.Duration,
) string {
	callsign, e := o.Message.AwaitCallsign(x, sessionIdentifier, since, hold)
	assert.NoError(o.t, e)

	return callsign
}
