package worker

import "context"

func (w *Worker) measureRuns(x context.Context) error {
	runs, e := w.runs(x)

	if e != nil {
		return e
	}

	w.failed.Reset()
	w.end.Reset()

	for name, r := range runs {
		if !r.ExecMainExit.IsZero() {
			w.end.WithLabelValues(name).Set(float64(r.ExecMainExit.Unix()))
		} else if !r.Failed() {
			continue
		}

		w.failed.WithLabelValues(name).Set(flag(r.Failed()))
	}

	return nil
}
