package mock_client

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/target"
)

func New() *Client {
	result := &Client{
		sessions: []*target.Target{},
		events:   make(chan *stream_event.Event, constant.MockEventBuffer),
	}

	return result
}
