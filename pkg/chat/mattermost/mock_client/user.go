package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) User(
	_ context.Context,
	q *user_query.Query,
) (*model.User, error) {
	if c.Failure != nil {
		return nil, c.Failure
	}

	s := q.Criteria()

	switch s.Criterion {
	case constant.MattermostUserIdentifierCriterion:
		if result, okay := c.user[s.Identifier]; okay {
			return result, nil
		}

		return nil, not_found.New("user", s.Identifier)
	case constant.MattermostUserNameCriterion:
		for _, u := range c.user {
			if u.Username == s.Name {
				return u, nil
			}
		}

		return nil, not_found.New("user", s.Name)
	default:
		return nil, validation.New(constant.MattermostUserQueryUnset)
	}
}
