package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/firefox"
	"github.com/funtimecoding/soil/pkg/browser/unit/extension_peer"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/unit/base"
	"github.com/funtimecoding/soil/pkg/web/guard"
	"go.uber.org/goleak"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDaemonClosesItsClientOnce(t *testing.T) {
	s := base.New(t)
	s.Daemon.Close()
	s.Daemon.Close()
	assert.Integer(t, 1, s.Source.Closed)
}

func TestDaemonLeavesNothingRunningWithExtensionConnected(t *testing.T) {
	before := goleak.IgnoreCurrent()
	var c *firefox.Client
	o := option.New()
	o.DownloadDirectory = t.TempDir()
	o.Client = func() face.FirefoxClient {
		c = firefox.New()

		return c
	}
	d := daemon.New(
		o,
		logger.New(t.Context()),
		memory.New(),
		mock_recorder.New(),
	)
	m := http.NewServeMux()
	d.MountBridge(guard.New(m, nil))
	s := httptest.NewServer(m)
	x := extension_peer.Connect(t, s.URL)
	defer x.Disconnect()
	deadline := time.Now().Add(5 * time.Second)

	for _, e := c.Tabs(t.Context()); unavailable.Is(e); _, e = c.Tabs(t.Context()) {
		if time.Now().After(deadline) {
			t.Fatal("extension never connected")
		}

		time.Sleep(10 * time.Millisecond)
	}

	d.Close()
	s.Close()
	goleak.VerifyNone(t, before)
}
