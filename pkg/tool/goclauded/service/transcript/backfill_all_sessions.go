package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/backfill_result"
)

func (s *Service) BackfillAllSessions(x context.Context) (*backfill_result.Result, error) {
	r := backfill_result.New()
	sessions, e := s.store.AllSessions(x, 0, 0)

	if e != nil {
		return nil, e
	}

	for _, v := range sessions {
		if !system.FileExists(s.transcriptPath(v.Identifier)) {
			r.Skipped++

			continue
		}

		s.EnrichSession(x, v.Identifier)
		r.Enriched++
	}

	return r, nil
}
