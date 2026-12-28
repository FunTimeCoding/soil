package service_tester

import (
	"github.com/funtimecoding/soil/pkg/folder_watcher"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/service"
)

func (o *Tester) Watcher(v *service.Service) *folder_watcher.Watcher {
	o.t.Helper()

	return folder_watcher.New(
		v.HandleEvent,
		v.WatchedPaths(),
		logger.New(o.t.Context()),
		o.Reporter,
		v.SyncLogCache,
		v.EnrichFights,
		v.Cleanup,
	)
}
