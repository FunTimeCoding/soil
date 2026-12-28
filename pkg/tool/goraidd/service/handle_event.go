package service

import (
	"context"
	"github.com/fsnotify/fsnotify"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"path/filepath"
	"strings"
)

func (s *Service) HandleEvent(
	x context.Context,
	v fsnotify.Event,
) []error {
	listed := filepath.Base(v.Name) == gw2Constant.LogFile &&
		(v.Has(fsnotify.Create) || v.Has(fsnotify.Write))
	finished := strings.HasSuffix(
		v.Name,
		gw2Constant.DetailedWvWKillSuffix,
	) && v.Has(fsnotify.Create)

	if !listed && !finished {
		return nil
	}

	var result []error

	if listed {
		s.logger.Structured("log_cache_sync")
		result = append(result, s.SyncLogCache(x)...)
	}

	return append(result, s.EnrichFights(x)...)
}
