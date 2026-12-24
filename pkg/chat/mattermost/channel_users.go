package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) ChannelUsers(
	x context.Context,
	h *model.Channel,
) ([]*model.User, error) {
	var result []*model.User
	var page int

	for {
		users, r, e := c.client.GetUsersInChannel(
			x,
			h.Id,
			page,
			constant.MattermostPageSize,
			constant.MattermostEmptyEntityTag,
		)

		if e != nil {
			return nil, wrapError(r, e)
		}

		if len(users) == 0 {
			break
		}

		result = append(result, users...)
		page++
	}

	return result, nil
}
