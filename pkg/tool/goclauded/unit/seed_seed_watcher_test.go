package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/seed_watcher"
	"go.uber.org/goleak"
	"testing"
)

func TestCancelledStartEndsSeedWatcher(t *testing.T) {
	w := seed_watcher.New(
		func(context.Context, []discovered_file.File) error { return nil },
		t.TempDir(),
		logger.New(t.Context()),
		memory.New(),
	)
	defer w.Close()
	before := goleak.IgnoreCurrent()
	x, cancel := context.WithCancel(t.Context())
	w.Start(x)
	cancel()
	goleak.VerifyNone(t, before)
}

func TestNeverStartedSeedWatcherCloses(t *testing.T) {
	w := seed_watcher.New(
		func(context.Context, []discovered_file.File) error { return nil },
		t.TempDir(),
		logger.New(t.Context()),
		memory.New(),
	)
	w.Close()
	w.Close()
}
