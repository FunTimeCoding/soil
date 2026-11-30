package daemon

import (
	browserConstant "github.com/funtimecoding/soil/pkg/browser/constant"
	"github.com/funtimecoding/soil/pkg/browser/ladybird/types/message"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/navigation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/tab_map"
)

func dispatch(
	w *navigation.Watcher,
	t *tab_map.Map,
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
