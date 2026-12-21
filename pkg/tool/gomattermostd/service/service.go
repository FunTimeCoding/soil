package service

import (
	chat "github.com/funtimecoding/soil/pkg/chat/face"
	soilFace "github.com/funtimecoding/soil/pkg/face"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/peer"
	"github.com/funtimecoding/soil/pkg/peer/outage_tracker"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/socket_watcher"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/worker/topic_runner"
	"github.com/funtimecoding/soil/pkg/watch/notifier"
	"github.com/funtimecoding/soil/pkg/watch/pending_digest"
	"time"
)

type Service struct {
	store      *store.Store
	mattermost chat.MattermostClient
	guard      *peer.Guard
	notifier   *notifier.Notifier
	watcher    *socket_watcher.Watcher
	pending    *pending_digest.Pending
	outages    *outage_tracker.Tracker
	monitor    *topic_runner.Runner
	logger     *logger.Logger
	reporter   soilFace.Reporter
	debounce   time.Duration
	purge      time.Duration
}
