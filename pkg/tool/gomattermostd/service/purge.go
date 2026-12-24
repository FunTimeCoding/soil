package service

import (
	"context"
	goclaudedConstant "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/watch/digest"
	"time"
)

func (s *Service) Purge(x context.Context) []error {
	if s.watcher == nil {
		return nil
	}

	pruned, e := s.store.Prune(x, time.Now().Add(-s.purge))

	if e != nil {
		return []error{e}
	}

	var result []error
	dropped := map[string][]string{}

	for _, v := range pruned {
		dropped[v.Callsign] = append(dropped[v.Callsign], v.Label())

		if f := s.forgetIfUnwatched(context.WithoutCancel(x), v.RootIdentifier); f != nil {
			result = append(result, f)
		}
	}

	for callsign, labels := range dropped {
		if f := s.notifier.Notify(
			x,
			callsign,
			digest.Dropped(labels, s.purge),
			goclaudedConstant.DeliveryQueued,
		); f != nil {
			result = append(result, f)
		}
	}

	if len(pruned) > 0 {
		s.logger.Structured("subscription_purge", "count", len(pruned))
	}

	return result
}
