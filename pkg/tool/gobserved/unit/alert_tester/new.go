package alert_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
	"time"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{Reporter: memory.New(), clock: time.Now, t: t}
	WithInstances("alfa")(result)

	for _, f := range o {
		f(result)
	}

	return result
}
