package service_tester

import (
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/service"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/worker/raid_log_watcher"
)

func (o *Tester) Watcher(v *service.Service) *raid_log_watcher.Watcher {
	o.t.Helper()

	return raid_log_watcher.New(
		v.HandleEvent,
		v.WatchedPaths(),
		logger.New(o.t.Context()),
		o.Reporter,
		v.SyncLogCache,
		v.EnrichExisting,
		v.Cleanup,
	)
}
