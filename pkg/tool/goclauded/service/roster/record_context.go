package roster

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
)

func (s *Service) RecordContext(
	x context.Context,
	identifier string,
	percent int,
	window int,
	model string,
) error {
	updates := map[string]any{constant.ContextPercentColumn: percent}

	if window > 0 {
		updates[constant.ContextWindowColumn] = window
	}

	if model != "" {
		updates[constant.ModelColumn] = model
	}

	return s.store.UpdateFields(x, identifier, updates)
}
