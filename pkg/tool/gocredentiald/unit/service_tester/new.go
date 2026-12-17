package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/keepass"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/service"
	"testing"
	"time"
)

func New(
	t *testing.T,
	path string,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{Reporter: memory.New(), now: time.Now, t: t}

	for _, f := range o {
		f(result)
	}

	result.service = service.New(
		keepass.MustNew(path, "secret"),
		path,
		"secret",
		result.revealed,
		result.now,
		logger.New(t.Context()),
		result.Reporter,
	)

	return result
}
