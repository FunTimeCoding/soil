package store

import (
	"github.com/funtimecoding/soil/pkg/chat/telegram/database/channel"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (s *Store) MustChannel(name string) *channel.Channel {
	result, e := s.Channel(name)
	errors.PanicOnError(e)

	return result
}
