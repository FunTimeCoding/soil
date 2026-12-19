package sourced_worker

import "github.com/funtimecoding/soil/pkg/face"

func New(p face.Peer) *Worker {
	return &Worker{peer: p}
}
