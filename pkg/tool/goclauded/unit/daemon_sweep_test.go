package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/peer_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
	"time"
)

func TestSessionPastItsWindowIsNotSweptWhenDaemonStarts(t *testing.T) {
	o := peer_tester.New(t).DaemonOption()
	s := store_tester.New(t, store_tester.WithFile(o.LitePath))
	r := s.EnsureSession("session-1")
	s.Announce(r.Callsign, "working through an outage", "")
	later := time.Now().UTC().Add(2 * time.Hour)
	o.Clock = func() time.Time { return later }
	d := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		memory.New(),
		mock_recorder.New(),
		prometheus.NewRegistry(),
	)
	t.Cleanup(d.Close)
	workers := d.Workers()

	for _, w := range workers {
		w.Start(t.Context())
	}

	for _, w := range workers {
		w.Close()
	}

	assert.String(t, "", s.GetSession("session-1").TimeoutKind)
}
