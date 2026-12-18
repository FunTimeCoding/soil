package user_map

import (
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/mattermost/mattermost/server/public/model"
)

func (m *Map) User(q *user_query.Query) *model.User {
	c := q.Criteria()

	switch c.Criterion {
	case constant.MattermostUserIdentifierCriterion:
		return m.users[c.Identifier]
	case constant.MattermostUserNameCriterion:
		if identifier, okay := m.identifiers[c.Name]; okay {
			return m.users[identifier]
		}

		return nil
	default:
		return nil
	}
}
