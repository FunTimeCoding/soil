package runner

import "github.com/funtimecoding/soil/pkg/errors/classify"

func (r *Runner) capture(e error) {
	if e != nil && classify.Reportable(e) {
		r.reporter.CaptureException(e)
	}
}
