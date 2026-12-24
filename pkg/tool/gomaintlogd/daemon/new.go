package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/model_context"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/option"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/server"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/service"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/web"
)

func New(
	x context.Context,
	o *option.Log,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	n := notifier.New()
	v := service.New(store.New(d), n)
	result := &Daemon{
		database:     d,
		service:      v,
		modelContext: model_context.New(v, r, t, l, o.Authorization != nil),
		web:          web.New(v, n, r),
	}
	result.server = server.New(result.service, r, t)

	return result
}
