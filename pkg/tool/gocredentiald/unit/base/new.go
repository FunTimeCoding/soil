package base

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/telemetry/mock_recorder"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/daemon"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/option"
	"testing"
)

func New(
	t *testing.T,
	path string,
) *Server {
	t.Helper()
	o := option.New()
	o.Database = path
	o.Password = "secret"
	s := model_context_server.New(t, &o.Web)
	r := memory.New()
	d := daemon.New(o, logger.New(context.Background()), r, mock_recorder.New())
	t.Cleanup(
		func() {
			if !s.Mounted() {
				d.Close()
			}
		},
	)

	return &Server{Path: path, Reporter: r, daemon: d, served: s, t: t}
}
