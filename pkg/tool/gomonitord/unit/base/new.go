package base

import (
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/option"
	"path/filepath"
	"testing"
)

func New(t *testing.T) *Server {
	t.Helper()
	o := option.New()
	o.LitePath = filepath.Join(t.TempDir(), "gomonitord.db")

	return &Server{
		Reporter: memory.New(),
		option:   o,
		served:   model_context_server.New(t, &o.Web),
		t:        t,
	}
}
