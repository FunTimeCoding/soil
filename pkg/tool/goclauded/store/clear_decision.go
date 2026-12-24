package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"gorm.io/gorm"
)

func (s *Store) ClearDecision(
	x context.Context,
	identifier uint,
	line string,
	heard string,
) error {
	return relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			state, e := currentState(t, identifier)

			if e != nil {
				return e
			}

			if heard != "" && state == constant.StateOpen {
				if f := recordInput(
					t,
					identifier,
					constant.InputKindOther,
					constant.InputChannelConversation,
					heard,
					s.clock(),
				); f != nil {
					return f
				}

				state = constant.StateDecided
			}

			resolution := constant.ResolutionDefault

			if state == constant.StateDecided {
				resolution = constant.ResolutionInput
			}

			return t.Model(decision.Stub()).Where(
				"identifier = ?",
				identifier,
			).Updates(
				map[string]any{"clear_line": line, "resolution": resolution},
			).Error
		},
	)
}
