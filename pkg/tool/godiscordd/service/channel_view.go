package service

import (
	"context"
	"github.com/disgoorg/snowflake/v2"
	"github.com/funtimecoding/soil/pkg/tool/godiscordd/constant"
	"time"
)

func (s *Service) ChannelView(
	x context.Context,
	guild snowflake.ID,
	channel snowflake.ID,
) (*View, error) {
	result, e := s.GuildView(x, guild)

	if e != nil {
		return nil, e
	}

	result.Channel, e = s.Channel(x, channel)

	if e != nil {
		return nil, e
	}

	result.Messages, _, e = s.History(
		x,
		channel,
		time.Time{},
		constant.WebHistoryLimit,
	)

	if e != nil {
		return nil, e
	}

	return result, nil
}
