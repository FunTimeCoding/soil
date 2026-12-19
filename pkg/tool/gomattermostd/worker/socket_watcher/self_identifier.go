package socket_watcher

import (
	"context"
	"github.com/funtimecoding/soil/pkg/peer"
)

func (w *Watcher) selfIdentifier() string {
	w.once.Do(
		func() {
			result, e := peer.Guarded(
				context.Background(),
				w.guard,
				w.client.Me,
			)

			if e != nil {
				w.report(e)

				return
			}

			w.self = result.Id
		},
	)

	return w.self
}
