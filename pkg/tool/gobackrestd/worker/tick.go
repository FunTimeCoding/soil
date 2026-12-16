package worker

import "context"

func (w *Worker) tick(x context.Context) []error {
	var result []error

	if e := w.measureBackups(x); e != nil {
		result = append(result, e)
	}

	if e := w.measureRuns(x); e != nil {
		result = append(result, e)
	}

	return result
}
