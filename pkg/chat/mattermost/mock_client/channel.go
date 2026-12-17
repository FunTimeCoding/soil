package mock_client

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/constant"
	"github.com/funtimecoding/soil/pkg/chat/mattermost/types/channel_query"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/mattermost/mattermost/server/public/model"
)

func (c *Client) Channel(
	_ context.Context,
	q *channel_query.Query,
) (*model.Channel, error) {
	s := q.Criteria()

	if s.Criterion == constant.MattermostChannelNameCriterion {
		c.record("Channel", s.Name)
	}

	if c.Failure != nil {
		return nil, c.Failure
	}

	switch s.Criterion {
	case constant.MattermostChannelIdentifierCriterion:
		return &model.Channel{Id: s.Identifier}, nil
	case constant.MattermostChannelNameCriterion:
		return &model.Channel{Id: s.Name, Name: s.Name}, nil
	default:
		return nil, validation.New(constant.MattermostChannelQueryUnset)
	}
}
