package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_statistic"
	"gorm.io/gorm"
)

func (s *Store) DecisionStatistics(x context.Context) ([]*decision_statistic.Statistic, error) {
	var decisions []*decision.Decision

	if e := relational.ReadSnapshot(
		s.database.WithContext(x),
		func(t *gorm.DB) error {
			return t.Preload(
				"Turns",
			).Order(constant.IdentifierColumn).Find(&decisions).Error
		},
	); e != nil {
		return nil, e
	}
	index := map[string]*decision_statistic.Statistic{}
	var result []*decision_statistic.Statistic

	for _, v := range decisions {
		found, okay := index[v.Session]

		if !okay {
			found = decision_statistic.New(v.Session)
			index[v.Session] = found
			result = append(result, found)
		}

		found.Emitted++
		found.Bumped += v.Bumped
		found.Turns += len(v.Turns)

		switch v.State {
		case constant.StateDecided:
			found.Decided++

			if v.InputChannel == constant.InputChannelConversation {
				found.Bypassed++
			}
		case constant.StateDeclined:
			found.Declined++
		case constant.StateIrrelevant:
			found.Irrelevant++
		case constant.StatePostponed:
			found.Postponed++
		}

		if v.Resolution == constant.ResolutionDefault {
			found.Defaulted++
		}

		if v.State == constant.StateOpen && v.ClearLine == "" {
			found.Abandoned++
		}
	}

	return result, nil
}
