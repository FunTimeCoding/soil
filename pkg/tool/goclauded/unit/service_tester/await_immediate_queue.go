package service_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/queue"
	"github.com/funtimecoding/soil/pkg/web/stopping"
	"time"
)

func (o *Tester) AwaitImmediateQueue(
	x context.Context,
	sessionIdentifier string,
	callsign string,
	hold time.Duration,
) []queue.Entry {
	drained, e := o.Message.AwaitImmediateQueue(
		stopping.WithDone(x, o.stop),
		sessionIdentifier,
		callsign,
		hold,
	)
	assert.NoError(o.t, e)

	return drained
}
