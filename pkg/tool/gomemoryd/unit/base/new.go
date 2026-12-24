package base

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"testing"
)

func New(
	t *testing.T,
	option ...service_tester.Option,
) *Server {
	t.Helper()
	o := service_tester.New(t, option...)
	s := model_context_server.New(t, o.Web())
	s.Mount(o.Daemon())
	d := connection.New(logger.New(t.Context()), o.Path)
	migrate.AutoMigrate(t.Context(), d)
	t.Cleanup(func() { errors.PanicClose(d) })

	return &Server{
		t:             t,
		database:      d,
		store:         store.New(d),
		indexer:       o.Indexer,
		Reporter:      o.Reporter,
		ContextServer: s,
	}
}
