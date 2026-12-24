package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/cross_service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
	"net/http"
	"sync/atomic"
	"testing"
)

func TestWatcherStartUpRunsUnderStartContext(t *testing.T) {
	var lookups atomic.Int64
	r := cross_service_tester.New(
		t,
		func(m *http.ServeMux) {
			m.HandleFunc(
				"/api/v4/posts/",
				func(w http.ResponseWriter, _ *http.Request) {
					lookups.Add(1)
					w.WriteHeader(http.StatusNotFound)
				},
			)
		},
		0,
	)
	r.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	x, cancel := context.WithCancel(t.Context())
	cancel()

	for _, w := range r.Daemon.Workers() {
		if v, okay := w.(*socket_watcher.Watcher); okay {
			v.Start(x)
			v.Close()
		}
	}

	assert.Integer(t, int64(0), lookups.Load())
}
