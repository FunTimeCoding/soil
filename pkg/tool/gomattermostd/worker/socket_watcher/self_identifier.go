package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (w *Watcher) selfIdentifier(x context.Context) string {
	w.selfMutex.Lock()
	defer w.selfMutex.Unlock()

	if w.self != "" {
		return w.self
	}

	result, e := peer.Guarded(x, w.guard, w.client.Me)

	if e != nil {
		if x.Err() == nil {
			w.report(e)
		}

		return ""
	}

	w.self = result.Id

	return w.self
}
