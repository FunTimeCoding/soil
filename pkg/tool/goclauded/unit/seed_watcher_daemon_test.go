package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/discovered_file"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/seed_watcher"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcherSyncsWhatItFindsAtStart(t *testing.T) {
	directory := t.TempDir()
	assert.NoError(
		t,
		os.WriteFile(
			filepath.Join(directory, "alfa.md"),
			[]byte("# Alfa"),
			0o644,
		),
	)
	found := make(chan []discovered_file.File, 1)
	w := seed_watcher.New(
		func(_ context.Context, files []discovered_file.File) error {
			found <- files

			return nil
		},
		directory,
		logger.New(t.Context()),
		memory.New(),
	)
	w.Start(t.Context())
	defer w.Close()

	select {
	case files := <-found:
		assert.Count(t, 1, files)
		assert.String(t, "alfa", files[0].Name)
	case <-time.After(5 * time.Second):
		t.Fatal("the watcher synced nothing")
	}
}

func TestWatcherClosesOnlyAfterItsSyncReturns(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	w := seed_watcher.New(
		func(context.Context, []discovered_file.File) error {
			close(entered)
			<-release

			return nil
		},
		t.TempDir(),
		logger.New(t.Context()),
		memory.New(),
	)
	w.Start(t.Context())
	<-entered
	closed := make(chan struct{})
	go func() {
		w.Close()
		close(closed)
	}()

	select {
	case <-closed:
		t.Fatal("the watcher closed while its sync was in flight")
	case <-time.After(100 * time.Millisecond):
	}

	close(release)
	<-closed
}
