package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/tracker"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"time"
)

func (s *Service) RefreshSession(
	x context.Context,
	identifier string,
	state *tracker.State,
) error {
	updates := map[string]any{}

	if state.Slug != "" {
		updates[constant.Slug] = state.Slug
	}

	if state.WorkDirectory != "" {
		updates["work_directory"] = state.WorkDirectory
	}

	if state.Branch != "" {
		updates["branch"] = state.Branch
	}

	if state.FirstTimestamp != "" {
		updates["session_timestamp"] = state.FirstTimestamp

		if t, e := time.Parse(
			time.RFC3339Nano,
			state.FirstTimestamp,
		); e == nil {
			updates[constant.StartTimeColumn] = t
		}
	}

	if state.LastTimestamp != "" {
		if t, e := time.Parse(time.RFC3339Nano, state.LastTimestamp); e == nil {
			updates[constant.LastActivityTimeColumn] = t
		}
	}

	if state.Lines > 0 {
		updates["lines"] = state.Lines
	}

	if state.UserMessageCount > 0 {
		updates["turn_count"] = state.UserMessageCount
	}

	if state.FirstMessage != "" {
		updates["first_message"] = state.FirstMessage
	}

	if len(state.Usage) > 0 {
		updates[constant.TokenUsageColumn] = string(
			notation.Marshal(state.Usage),
		)
	}

	if len(updates) == 0 {
		return nil
	}

	return s.store.UpdateFields(x, identifier, updates)
}
