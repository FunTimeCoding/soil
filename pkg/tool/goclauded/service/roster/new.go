package roster

import (
	"github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/message"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/service/session"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/session_cache"
	"time"
)

func New(
	s *store.Store,
	messages *message.Service,
	sessions *session.Service,
	cache *session_cache.Cache,
	n face.EventNotifier,
	clock func() time.Time,
	l *logger.Logger,
) *Service {
	return &Service{
		store:    s,
		message:  messages,
		session:  sessions,
		cache:    cache,
		notifier: n,
		clock:    clock,
		logger:   l,
	}
}
