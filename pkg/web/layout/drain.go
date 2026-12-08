package layout

import "github.com/funtimecoding/soil/pkg/event/stream_event"

func drain(c chan *stream_event.Event) []*stream_event.Event {
	var result []*stream_event.Event

	for {
		select {
		case e := <-c:
			if e != nil {
				result = append(result, e)
			}
		default:
			return result
		}
	}
}
