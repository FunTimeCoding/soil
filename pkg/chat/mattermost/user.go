package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) User(
	x context.Context,
	q *user_query.Query,
) (*model.User, error) {
	s := q.Criteria()

	switch s.Criterion {
	case constant.MattermostUserIdentifierCriterion:
		return c.cachedUser(x, s.Identifier)
	case constant.MattermostUserNameCriterion:
		result, r, e := c.client.GetUserByUsername(
			x,
			s.Name,
			constant.MattermostEmptyEntityTag,
		)

		return result, wrapError(r, e)
	default:
		return nil, validation.New(constant.MattermostUserQueryUnset)
	}
}
