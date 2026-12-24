package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/lifecycle"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/cross_service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/mattermost_server"
	"testing"
	"time"
)

func TestShutdownInLifecycleOrderStillFlushesWindow(t *testing.T) {
	asked := make(chan struct{}, 1)
	release := make(chan struct{})
	close(release)
	r := cross_service_tester.New(
		t,
		mattermost_server.HeldAuthor(asked, release),
		time.Hour,
	)
	r.Goclauded.Store.HoldCallsign("kilo-session", "kilo")
	r.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	r.Start()
	r.PushReply(asked)
	time.Sleep(10 * constant.FixtureFlushInterval)
	assert.Count(t, 0, r.Goclauded.Store.PendingNotifications("kilo-session"))
	lifecycle.New(logger.New(t.Context())).
		WithWorkers(r.Daemon.Workers()...).
		Close()
	r.Daemon.Close()
	assert.Count(t, 1, r.Goclauded.Store.PendingNotifications("kilo-session"))
}
