package message_worker

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (w *Worker) settle(e error) {
	if e == nil {
		return
	}

	if classify.Reportable(e) {
		w.reporter.CaptureException(e)

		return
	}

	w.logger.Plain("message refused: %v", e)
}
