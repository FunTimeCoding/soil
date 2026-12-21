package mattermost

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Channel(
	x context.Context,
	q *channel_query.Query,
) (*model.Channel, error) {
	s := q.Criteria()

	switch s.Criterion {
	case constant.MattermostChannelIdentifierCriterion:
		result, r, e := c.client.GetChannel(x, s.Identifier)

		return result, wrapError(r, e)
	case constant.MattermostChannelNameCriterion:
		t := s.Team

		if t == nil && c.teamName == "" {
			return nil, validation.New(constant.MattermostChannelTeamless)
		}

		if t == nil {
			d, e := c.DefaultTeam(x)

			if e != nil {
				return nil, e
			}

			t = d
		}

		result, r, e := c.client.GetChannelByName(
			x,
			s.Name,
			t.Id,
			constant.MattermostEmptyEntityTag,
		)

		return result, wrapError(r, e)
	default:
		return nil, validation.New(constant.MattermostChannelQueryUnset)
	}
}
