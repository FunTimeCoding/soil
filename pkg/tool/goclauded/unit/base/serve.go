package base

import (
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/daemon"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/peer_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/store_tester"
	"github.com/funtimecoding/soil/pkg/web/option"
	"github.com/prometheus/client_golang/prometheus"
	"path/filepath"
	"testing"
	"time"
)

func serve(
	t *testing.T,
	hold time.Duration,
	seedDirectory string,
	d *peer_tester.Peers,
) *Server {
	t.Helper()
	path := filepath.Join(t.TempDir(), "goclauded.sqlite")
	s := store_tester.New(t, store_tester.WithFile(path))
	o := d.Option(path, s.Clock())
	o.ChannelHold = hold
	o.SeedDirectory = seedDirectory
	y := prometheus.NewRegistry()
	g := daemon.New(
		t.Context(),
		o,
		logger.New(t.Context()),
		d.Reporter,
		mock_recorder.New(),
		y,
	)
	t.Cleanup(g.Close)
	c := model_context_server.New(t, option.New(""))
	c.Mount(g)

	return &Server{
		Peers:         d,
		t:             t,
		daemon:        g,
		registry:      y,
		option:        o,
		Store:         s,
		ContextServer: c,
	}
}
