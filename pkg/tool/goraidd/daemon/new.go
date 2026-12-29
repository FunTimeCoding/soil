package daemon

import (
	"context"
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/folder_watcher"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/option"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/server"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/service"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/store"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/web"
	goraidparsedConstant "github.com/funtimecoding/soil/pkg/tool/goraidparsed/constant"
)

func New(
	x context.Context,
	o *option.Raid,
	l *logger.Logger,
	r face.Reporter,
	t face.Recorder,
) *Daemon {
	d := relational.Open(l, o.PostgresLocator, o.LitePath)
	migrate.AutoMigrate(d.WithContext(x))
	p := o.Parser()
	result := &Daemon{
		database: d,
		parser:   p,
		parserGuard: peer.New(
			goraidparsedConstant.Identity.Name(),
			"",
			p,
			l,
			r,
		),
		logger:   l,
		reporter: r,
	}
	v := service.New(
		store.New(d),
		p,
		result.parserGuard,
		o.LogCachePath,
		o.LogPath,
		o.ElitePath,
		o.OutputPath,
		o.Clock,
		o.FirstRaidDay,
		l,
	)
	result.service = v
	result.web = web.New(v, r)
	result.watcher = folder_watcher.New(
		v.HandleEvent,
		v.WatchedPaths(),
		l,
		r,
		v.SyncLogCache,
		v.EnrichFights,
		v.Cleanup,
		v.ClearStaleUploads,
	)
	result.server = server.New(result.service, r, t)

	return result
}
