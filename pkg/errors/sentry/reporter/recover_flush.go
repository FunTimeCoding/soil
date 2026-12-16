package reporter

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	interruptConstant "github.com/funtimecoding/soil/pkg/interrupt/constant"
	"os"
)

func (r *Reporter) RecoverFlush(v any) {
	if errors.Interrupted(v) {
		r.Close()
		os.Exit(interruptConstant.ExitCode)
	}

	if v != nil && r.echo {
		r.print(v, "", nil)
	}

	if r.hub != nil {
		r.hub.Recover(v)
		sentry.Flush(r.hub)
	}

	r.Close()

	if v != nil {
		errors.Printf("Captured panic: %v\n", v)
		os.Exit(1)
	}
}
