package worker

import "context"

func (w *Worker) tick(x context.Context) []error {
	latest, e := w.latest(x)

	if e != nil {
		return []error{e}
	}

	w.gauge.Reset()

	for k, r := range latest {
		w.gauge.WithLabelValues(
			w.owner,
			k.Repository,
			k.Workflow,
			k.Branch,
			r.Conclusion,
		).Set(1)
	}

	return nil
}
