package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/watch/digest/event"
)

func (w *Watcher) WithFlush(
	f func(context.Context, map[string][]*event.Event),
) *Watcher {
	w.flush = f

	return w
}
