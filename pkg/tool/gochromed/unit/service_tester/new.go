package service_tester

import (
	"github.com/funtimecoding/soil/pkg/browser/chromium/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"testing"
)

func New(t *testing.T) *Tester {
	t.Helper()

	return &Tester{Chromium: mock_client.New(t), Reporter: memory.New(), t: t}
}
