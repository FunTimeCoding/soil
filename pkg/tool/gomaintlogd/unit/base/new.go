package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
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
	s := model_context_server.New(t, &l.Web, o...)
	r := memory.New()
	d := daemon.New(
		t.Context(),
		l,
		logger.New(t.Context()),
		r,
		mock_recorder.New(),
	)
	s.Mount(d)

	return &Server{
		Reporter:      r,
		LitePath:      l.LitePath,
		t:             t,
		ContextServer: s,
	}
}
