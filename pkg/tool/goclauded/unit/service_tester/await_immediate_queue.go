package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"time"
)

func (o *Tester) AwaitImmediateQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	hold time.Duration,
) []queue.Entry {
	drained, e := o.Message.AwaitImmediateQueue(
		x,
		sessionIdentifier,
		callsign,
		hold,
	)
	assert.NoError(o.t, e)

	return drained
}
