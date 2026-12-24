package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestInterruptedSendLeavesNoMessage(t *testing.T) {
	s := service_tester.New(t)
	sender := s.Check("session-1")
	first := s.Check("session-2")
	second := s.Check("session-3")
	d := s.Store.Store.Database(t.Context())
	assert.NoError(
		t,
		d.Exec(
			`CREATE TRIGGER refuse_second BEFORE INSERT ON queue
			WHEN NEW.session_identifier = 'session-3'
			BEGIN SELECT RAISE(ABORT, 'refused'); END`,
		).Error,
	)
	_, e := s.Message.Send(
		t.Context(),
		sender.Callsign,
		[]string{first.Callsign, second.Callsign},
		"hello",
		constant.DeliveryQueued,
	)
	var messages int64
	var entries int64
	assert.NoError(
		t,
		d.Raw("SELECT COUNT(*) FROM message").Scan(&messages).Error,
	)
	assert.NoError(
		t,
		d.Raw(
			"SELECT COUNT(*) FROM queue WHERE kind = ?",
			constant.QueueMessage,
		).Scan(&entries).Error,
	)
	assert.Integer(t, int64(0), messages)
	assert.Integer(t, int64(0), entries)
	assert.Error(t, e)
}

func TestCancelledCallerSendsNoMessage(t *testing.T) {
	s := service_tester.New(t)
	sender := s.Check("session-1")
	first := s.Check("session-2")
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.Message.Send(
		x,
		sender.Callsign,
		[]string{first.Callsign},
		"hello",
		constant.DeliveryQueued,
	)
	var messages int64
	assert.NoError(
		t,
		s.Store.Store.Database(t.Context()).
			Raw("SELECT COUNT(*) FROM message").
			Scan(&messages).Error,
	)
	assert.Integer(t, int64(0), messages)
	assert.ErrorIs(t, e, context.Canceled)
}
