package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_choice"
	"gorm.io/gorm"
)

func (s *Store) PushDecision(
	x context.Context,
	session string,
	prompt string,
	defaultAction string,
	labels []string,
	frames []string,
) (*decision.Decision, error) {
	var result *decision.Decision
	e := relational.WriteSerializable(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			resolved, f := resolveFrames(t, session, frames)

			if f != nil {
				return f
			}

			var choices []*decision_choice.Choice

			for i, v := range labels {
				choices = append(choices, decision_choice.New(v, i+1))
			}

			result = decision.New(
				session,
				prompt,
				defaultAction,
				choices,
				resolved,
			)

			return t.Create(result).Error
		},
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
