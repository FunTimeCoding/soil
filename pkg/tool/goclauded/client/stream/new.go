package stream

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/stream_event"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/bearer"
	"github.com/funtimecoding/soil/pkg/web/stall_client/pool"
)

func New(
	p *pool.Pool,
	target string,
	token string,
	events chan<- *stream_event.Event,
) *Stream {
	return &Stream{
		requester: requester.New(locator.NewOrigin(target)).
			WithClient(p.Client()).
			WithAuthorizer(bearer.New(token)),
		locator: target,
		events:  events,
	}
}
