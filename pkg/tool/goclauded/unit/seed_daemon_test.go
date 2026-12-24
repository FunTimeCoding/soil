package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_daemon_tester"
	"testing"
)

func TestDaemonWatchesSeedsOnlyWithDirectory(t *testing.T) {
	assert.Count(
		t,
		0,
		seed_daemon_tester.Watchers(base.New(t).Daemon().Workers()),
	)
	assert.Count(
		t,
		1,
		seed_daemon_tester.Watchers(
			base.New(t, base.WithSeedDirectory(t.TempDir())).Daemon().Workers(),
		),
	)
}
