package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/user_query"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) cachedUser(
	x context.Context,
	identifier string,
) (*model.User, error) {
	if u := c.user.User(user_query.New().Identifier(identifier)); u != nil {
		return u, nil
	}

	result, r, e := c.client.GetUser(
		x,
		identifier,
		constant.MattermostEmptyEntityTag,
	)

	if e != nil {
		return nil, wrapError(r, e)
	}

	c.user.Add(result)

	return result, nil
}
