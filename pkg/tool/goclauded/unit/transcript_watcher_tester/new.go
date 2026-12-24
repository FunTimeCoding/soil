package transcript_watcher_tester

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/transcript_watcher"
	"testing"
)

func New(t *testing.T) *transcript_watcher.Watcher {
	t.Helper()
	directory := t.TempDir()

	return transcript_watcher.New(
		func(context.Context) []error { return nil },
		func(context.Context, string, string) {},
		func() []string { return []string{directory} },
		t.TempDir(),
		logger.New(t.Context()),
		memory.New(),
	)
}
