package session

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/deletion"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/deletion_result"
)

func (s *Service) deleteCounts(x context.Context, r *session.Session) (*deletion_result.Result, error) {
	result := deletion_result.New(r.Identifier, r.Name)

	for _, c := range []deletion.CountTarget{
		{Read: s.store.CountSessionEvents, Target: &result.Events},
		{
			Read:   s.store.CountSessionEventMetadata,
			Target: &result.EventMetadata,
		},
		{Read: s.store.CountSessionCompletions, Target: &result.Completions},
		{Read: s.store.CountSessionSummaries, Target: &result.Summaries},
		{Read: s.store.CountSessionLabels, Target: &result.Labels},
		{Read: s.store.CountSessionPulses, Target: &result.Pulses},
		{
			Read:   s.store.CountSessionContextLoads,
			Target: &result.ContextLoads,
		},
	} {
		count, e := c.Read(x, r.Identifier)

		if e != nil {
			return nil, e
		}

		*c.Target = count
	}

	states, f := s.store.TrackerStates(x)

	if f != nil {
		return nil, f
	}

	if _, tracked := states[r.Identifier]; tracked {
		result.TrackerStates = 1
	}

	return result, nil
}
