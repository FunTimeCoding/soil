package socket_watcher

import "github.com/funtimecoding/soil/pkg/face"

func (w *Watcher) Peer() face.Peer {
	return w.supervisor
}
