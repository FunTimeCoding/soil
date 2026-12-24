package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision_session"
)

func (s *Store) DecisionSessions(x context.Context) ([]*decision_session.Session, error) {
	var decisions []*decision.Decision

	if e := s.database.WithContext(x).Order(constant.IdentifierColumn).Find(
		&decisions,
	).Error; e != nil {
		return nil, e
	}

	index := map[string]*decision_session.Session{}
	var result []*decision_session.Session

	for _, v := range decisions {
		found, okay := index[v.Session]

		if !okay {
			found = decision_session.New(v.Session)
			index[v.Session] = found
			result = append(result, found)
		}

		switch {
		case v.ClearLine != "":
			found.Cleared++
		case v.State == constant.StateOpen:
			found.Open++
		default:
			found.Pending++
		}

		found.Bumped += v.Bumped

		if v.UpdateTime.After(found.UpdateTime) {
			found.UpdateTime = v.UpdateTime
		}
	}

	return result, nil
}
