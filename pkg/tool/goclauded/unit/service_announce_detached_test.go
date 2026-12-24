package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"gorm.io/gorm"
	"testing"
)

func TestAnnounceOfCallerGoneStillTellsOthers(t *testing.T) {
	s := service_tester.New(t)
	announcer := s.Check("session-1")
	s.Check("session-2")
	x, cancel := context.WithCancel(t.Context())
	d := s.Store.Store.Database(t.Context())
	assert.NoError(
		t,
		d.Callback().Update().After("gorm:update").Register(
			"leave",
			func(g *gorm.DB) {
				if g.Statement.Table == "session" {
					cancel()
				}
			},
		),
	)
	e := s.Roster.Announce(x, "session-1", announcer.Callsign, "alfa", "")
	var events int64
	var told int64
	assert.NoError(
		t,
		d.Raw(
			"SELECT COUNT(*) FROM event WHERE kind = ?",
			constant.Announce,
		).Scan(&events).Error,
	)
	assert.NoError(
		t,
		d.Raw(
			"SELECT COUNT(*) FROM queue WHERE kind = ? AND session_identifier = ?",
			constant.QueueSessionAnnounce,
			"session-2",
		).Scan(&told).Error,
	)
	assert.Integer(t, int64(1), events)
	assert.Integer(t, int64(1), told)
	assert.NoError(t, e)
}
