package worker

import "context"

func (w *Worker) tick(x context.Context) []error {
	v, e := w.intents(x)

	if e != nil {
		return []error{e}
	}

	w.metric.SetIntents(v)

	return nil
}
