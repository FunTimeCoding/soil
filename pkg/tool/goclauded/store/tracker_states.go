package store

import (
	"context"
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tracker"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/tracker_state"
)

func (s *Store) TrackerStates(x context.Context) (map[string]*tracker.State, error) {
	var records []tracker_state.Record

	if e := s.database.WithContext(x).Find(&records).Error; e != nil {
		return nil, e
	}

	result := make(map[string]*tracker.State, len(records))

	for _, r := range records {
		state := tracker.New()

		if json.Unmarshal([]byte(r.Payload), state) != nil {
			continue
		}

		result[r.Identifier] = state
	}

	return result, nil
}
