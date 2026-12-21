package event_stream

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
	"github.com/funtimecoding/soil/pkg/web/face"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

func New(
	p *pool.Pool,
	target string,
	a face.Authorizer,
	events chan<- *stream_event.Event,
) *Stream {
	return &Stream{
		requester: requester.New(locator.NewOrigin(target)).
			WithClient(p.StreamClient()).
			WithAuthorizer(a),
		locator: target,
		events:  events,
	}
}
