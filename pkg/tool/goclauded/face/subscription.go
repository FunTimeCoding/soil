package face

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/stream_event"
)

type Subscription interface {
	face.Worker
	face.PeerSource
	Events() <-chan *stream_event.Event
}
