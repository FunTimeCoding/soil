package base

import (
	"github.com/funtimecoding/soil/pkg/browser/face"
	"github.com/funtimecoding/soil/pkg/browser/firefox/mock_client"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gofirefoxd/option"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	c := mock_client.New()
	o := option.New()
	o.DownloadDirectory = t.TempDir()
	o.Client = func() face.FirefoxClient { return c }
	s := model_context_server.New(t, &o.Web)
	r := memory.New()
	d := daemon.New(o, logger.New(t.Context()), r, mock_recorder.New())
	t.Cleanup(d.Close)
	s.Mount(d)

	return &Server{
		Source:        c,
		Daemon:        d,
		Reporter:      r,
		Directory:     o.DownloadDirectory,
		t:             t,
		ContextServer: s,
	}
}
