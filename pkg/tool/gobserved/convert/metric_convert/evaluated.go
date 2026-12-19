package metric_convert

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"time"
)

func evaluated(
	r *server.Rule,
	last time.Time,
	duration float64,
	failure string,
) {
	r.LastEvaluation = new(last.Format(time.RFC3339))

	if duration != 0 {
		r.EvaluationTime = new(duration)
	}

	if failure != "" {
		r.LastError = new(failure)
	}
}
