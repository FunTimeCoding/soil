package stream_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"testing"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{
		Notifier: notifier.New(),
		Reporter: memory.New(),
		Ended:    make(chan struct{}, 1),
		render:   pushText,
		t:        t,
	}

	for _, f := range o {
		f(result)
	}

	return result
}
