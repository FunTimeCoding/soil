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

type Service struct {
	store    *store.Store
	message  *message.Service
	session  *session.Service
	cache    *session_cache.Cache
	notifier face.EventNotifier
	clock    func() time.Time
	logger   *logger.Logger
}
