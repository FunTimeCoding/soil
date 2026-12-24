package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/cross_service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/event_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/unit/mattermost_server"
	"github.com/mattermost/mattermost/server/public/model"
	"testing"
	"time"
)

func TestWatcherRetriesRefusedReconnectAndReportsItOnce(t *testing.T) {
	r := cross_service_tester.New(
		t,
		mattermost_server.Notification,
		10*time.Millisecond,
	)
	r.Goclauded.Store.HoldCallsign("kilo-session", "kilo")
	r.Store.MustCreate(
		t.Context(),
		subscription.New("kilo", "alfa", "bravo", "papa"),
	)
	r.Start()
	r.Upstream.Push(
		event_tester.Posted(
			&model.Post{
				Id:       "reply",
				RootId:   "alfa",
				UserId:   "foxtrot",
				Message:  "first message",
				CreateAt: time.Now().UnixMilli(),
			},
		),
	)
	assert.Integer(t, 1, len(r.AwaitNotification()))
	r.Upstream.Refuse(2)
	r.Upstream.Drop()
	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) && r.Upstream.Accepted() < 2 {
		time.Sleep(20 * time.Millisecond)
	}

	assert.Integer(t, 2, r.Upstream.Accepted())
	r.Upstream.Push(
		event_tester.Posted(
			&model.Post{
				Id:       "second",
				RootId:   "alfa",
				UserId:   "foxtrot",
				Message:  "second message",
				CreateAt: time.Now().UnixMilli(),
			},
		),
	)
	result := r.AwaitNotification()
	assert.Integer(t, 1, len(result))
	assert.StringContains(t, "second message", result[0].Body)
	reported := r.Reporter.Events()
	assert.Count(t, 1, reported)
	assert.StringContains(t, "bad handshake", reported[0].Error.Error())
}
