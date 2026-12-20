package registered_worker

import "context"

func (w *Worker) Start(x context.Context) {
	w.Face.Start(x)
}
