package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/delivery_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestSendNotificationRefusesCallsignNobodyHolds(t *testing.T) {
	s := service_tester.New(t)
	_, e := s.Message.SendNotification(
		t.Context(),
		"Nobody",
		"downloader",
		"a file landed",
		constant.DeliveryQueued,
	)
	assert.Error(t, e)
	assert.True(t, not_found.Is(e))
	assert.StringContains(t, "Nobody", e.Error())
}

func TestSendNotificationReachesHolder(t *testing.T) {
	s := service_tester.New(t)
	r := s.Check("session-1")
	_, f := s.Message.SendNotification(
		t.Context(),
		r.Callsign,
		"downloader",
		"a file landed",
		constant.DeliveryQueued,
	)
	assert.NoError(t, f)
	drained := s.Check("session-1")
	assert.Count(
		t,
		1,
		delivery_tester.KindEntries(
			drained.Entries,
			constant.QueueNotification,
		),
	)
}
