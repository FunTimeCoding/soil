package service_tester

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/tool/gosqlited/unit/held_store"
	"testing"
	"time"
)

func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{
		Reporter:        memory.New(),
		Directory:       t.TempDir(),
		BackupDirectory: t.TempDir(),
		Held:            held_store.New(),
		names:           []string{"alfa"},
		moment:          time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC),
		t:               t,
	}

	for _, f := range o {
		f(result)
	}

	for _, n := range result.names {
		result.seed(n)
	}

	return result
}
