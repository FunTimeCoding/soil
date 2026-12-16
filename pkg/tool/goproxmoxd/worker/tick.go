package worker

import "context"

func (w *Worker) tick(x context.Context) []error {
	w.Poll(x)

	return nil
}
