package worker

import "context"

func (w *Worker) tick() []error {
	v, e := w.intents(context.Background())

	if e != nil {
		return []error{e}
	}

	w.metric.SetIntents(v)

	return nil
}
