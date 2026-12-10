package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) AllChannels(
	x context.Context,
	limit int,
	offset int,
) ([]*model.ChannelWithTeamData, error) {
	if limit <= 0 || limit > constant.MattermostMaxPerPage {
		limit = constant.MattermostMaxPerPage
	}

	if offset < 0 {
		offset = 0
	}

	page := offset / limit
	skip := offset % limit
	result, r, e := c.client.GetAllChannels(
		x,
		page,
		limit,
		constant.MattermostEmptyEntityTag,
	)

	if e != nil {
		return nil, wrapError(r, e)
	}

	if skip == 0 {
		return result, nil
	}

	if skip > len(result) {
		return nil, nil
	}

	result = result[skip:]
	next, s, f := c.client.GetAllChannels(
		x,
		page+1,
		limit,
		constant.MattermostEmptyEntityTag,
	)

	if f != nil {
		return nil, wrapError(s, f)
	}

	result = append(result, next...)

	if len(result) > limit {
		result = result[:limit]
	}

	return result, nil
}
