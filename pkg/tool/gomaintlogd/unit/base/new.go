package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/option"
	"path/filepath"
	"testing"
)

func New(
	t *testing.T,
	o ...model_context_server.Option,
) *Server {
	t.Helper()
	l := option.New()
	l.LitePath = filepath.Join(t.TempDir(), "maintenance.db")
	r := memory.New()
	d := daemon.New(l, logger.New(t.Context()), r)
	t.Cleanup(d.Close)
	result := &Server{
		Reporter:      r,
		LitePath:      l.LitePath,
		t:             t,
		ContextServer: model_context_server.Mount(t, d, r, o...),
	}
	t.Cleanup(result.ContextServer.Close)

	return result
}
