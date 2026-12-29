package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/gw2"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/gw2/log_manager/log"
	"github.com/funtimecoding/soil/pkg/system"
)

func (s *Service) SyncLogCache(x context.Context) []error {
	b, e := system.ReadBytes(s.logCachePath, gw2Constant.LogFile)

	if e != nil {
		return []error{e}
	}

	if x.Err() != nil {
		return nil
	}

	logs := log.NewSlice(zippedLogs(gw2.ParseLogs(b, false)))
	added, f := s.store.SaveLogEntries(x, logs)

	if f != nil {
		return []error{f}
	}

	s.logger.Structured("log_cache_synced", "total", len(logs), "new", added)

	return nil
}
