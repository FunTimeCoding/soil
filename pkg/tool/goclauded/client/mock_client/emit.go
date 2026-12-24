package mock_client

import "github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"

func (c *Client) Emit(e *stream_event.Event) {
	c.events <- e
}
