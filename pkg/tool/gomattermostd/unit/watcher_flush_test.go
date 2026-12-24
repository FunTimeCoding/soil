package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/types/subscription_query"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/cross_service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/mattermost_server"
	"testing"
	"time"
)

func TestFlushNotifiesEverySubscriberAndTouchesRoot(t *testing.T) {
	asked := make(chan struct{}, 1)
	release := make(chan struct{})
	close(release)
	r := cross_service_tester.New(
		t,
		mattermost_server.HeldAuthor(asked, release),
		0,
	)
	r.Goclauded.Store.HoldCallsign("kilo-session", "kilo")
	r.Goclauded.Store.HoldCallsign("lima-session", "lima")
	r.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	r.Store.MustCreate(
		t.Context(),
		subscription.New("lima", "alfa", "bravo", ""),
	)
	r.Store.MustTouchRoot(t.Context(), "alfa", time.Now().Add(-8*24*time.Hour))
	r.Start()
	r.PushReply(asked)
	r.Eventually(
		func() bool {
			return r.Store.MustSubscriptions(
				t.Context(),
				subscription_query.New().Root("alfa"),
			)[0].LastEventTime.After(
				time.Now().Add(-time.Minute),
			)
		},
	)
	kilo := r.Goclauded.Store.PendingNotifications("kilo-session")
	assert.Count(t, 1, kilo)
	assert.StringContains(t, "[papa]", kilo[0].Body)
	lima := r.Goclauded.Store.PendingNotifications("lima-session")
	assert.Count(t, 1, lima)
	assert.StringContains(t, "[alfa]", lima[0].Body)
}

func TestRootInsideItsWindowWaitsForCloseToFlush(t *testing.T) {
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
	r.Daemon.Close()
	assert.Count(t, 1, r.Goclauded.Store.PendingNotifications("kilo-session"))
}
