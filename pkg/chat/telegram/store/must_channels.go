package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustChannels(x context.Context) []*channel.Channel {
	result, e := s.Channels(x)
	errors.Panic(e)

	return result
}
