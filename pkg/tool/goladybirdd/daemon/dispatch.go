package daemon

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/navigation_tracker"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/external/tab_tracker"
)

func dispatch(
	w *navigation_tracker.Tracker,
	t *tab_tracker.Tracker,
	messages chan<- *message.Reply,
	blocked chan<- *message.Reply,
) func(*message.Reply) {
	return func(m *message.Reply) {
		w.Observe(m)

		if t.Observe(m) {
			offer(blocked, m)
		}

		if m.Method == browserConstant.LadybirdMessageEvent {
			offer(messages, m)
		}
	}
}
