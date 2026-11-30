package daemon

import "github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"

func offer(
	queue chan<- *message.Reply,
	m *message.Reply,
) {
	select {
	case queue <- m:
	default:
	}
}
