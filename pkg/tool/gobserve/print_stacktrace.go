package gobserve

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/errors/sentry/basic/response"
	"slices"
)

func printStacktrace(s *response.Stacktrace) {
	if s == nil {
		return
	}

	for _, f := range slices.Backward(s.Frames) {
		if !f.InApp {
			continue
		}

		console.Format("  %s (%s:%d)\n", f.Function, f.Filename, f.LineNo)
	}
}
