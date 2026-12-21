package daemon

import (
	"github.com/funtimecoding/soil/pkg/event/notifier"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/migrate"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/option"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/server"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/service"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/store"
)

func New(
	o *option.Monitor,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d)
	n := notifier.New()
	result := &Daemon{database: d, service: service.New(store.New(d, n), n)}
	result.server = server.New(result.service, r, t)

	return result
}
