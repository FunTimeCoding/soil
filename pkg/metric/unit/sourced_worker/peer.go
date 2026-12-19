package sourced_worker

import "github.com/funtimecoding/soil/pkg/face"

func (w *Worker) Peer() face.Peer {
	return w.peer
}
