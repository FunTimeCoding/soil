package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/transcript_watcher_tester"
	"go.uber.org/goleak"
	"testing"
)

func TestCancelledStartEndsTranscriptWatcher(t *testing.T) {
	w := transcript_watcher_tester.New(t)
	defer w.Close()
	before := goleak.IgnoreCurrent()
	x, cancel := context.WithCancel(t.Context())
	w.Start(x)
	cancel()
	goleak.VerifyNone(
		t,
		before,
		goleak.IgnoreAnyFunction(
			"github.com/fsnotify/fsnotify.(*kqueue).readEvents",
		),
		goleak.IgnoreAnyFunction(
			"github.com/fsnotify/fsnotify.(*inotify).readEvents",
		),
	)
}

func TestNeverStartedTranscriptWatcherCloses(t *testing.T) {
	transcript_watcher_tester.New(t).Close()
}
