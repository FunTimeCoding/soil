package store

import (
	"context"
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustChannel(x context.Context, name string) *channel.Channel {
	result, e := s.Channel(x, name)
	errors.Panic(e)

	return result
}
