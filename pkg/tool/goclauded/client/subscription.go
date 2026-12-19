package client

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer/connection_supervisor"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client/event_stream"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/client/event_subscription"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	clauded "github.com/funtimecoding/soil/pkg/tool/goclauded/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
)

func (c *Client) Subscription(
	name string,
	kinds []string,
	l *logger.Logger,
	r face.Reporter,
) clauded.Subscription {
	events := make(chan *stream_event.Event, constant.StreamBuffer)

	return event_subscription.New(
		connection_supervisor.New(
			constant.StreamPeer,
			event_stream.New(
				c.pool,
				c.streamLocator(name, kinds),
				c.authorizer,
				events,
			),
			l,
			r,
		),
		events,
	)
}
