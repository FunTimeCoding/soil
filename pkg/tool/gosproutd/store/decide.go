package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/store/decision"
)

func (s *Store) Decide(
	identifier uint,
	kind constant.InputKind,
	channel constant.InputChannel,
	value string,
) {
	errors.PanicOnError(
		s.mapper.Model(decision.Stub()).Where(
			"identifier = ?",
			identifier,
		).Updates(
			map[string]any{
				"state":         constant.StateDecided,
				"input_kind":    kind,
				"input_channel": channel,
				"input":         value,
				"input_time":    s.clock(),
			},
		).Error,
	)
}
