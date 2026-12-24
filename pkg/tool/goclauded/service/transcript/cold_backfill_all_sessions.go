package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/backfill_result"
)

func (s *Service) ColdBackfillAllSessions(x context.Context) (*backfill_result.Result, error) {
	r := backfill_result.New()
	sessions, e := s.store.AllSessions(x, 0, 0)

	if e != nil {
		return nil, e
	}

	for _, entry := range sessions {
		if !system.FileExists(s.transcriptPath(entry.Identifier)) {
			r.Skipped++

			continue
		}

		s.cache.GetOrCreate(entry.Identifier).Reset()
		s.EnrichSession(x, entry.Identifier)
		r.Enriched++
	}

	return r, nil
}
