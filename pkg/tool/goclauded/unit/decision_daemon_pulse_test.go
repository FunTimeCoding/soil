package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/base"
	"testing"
	"time"
)

func TestDaemonPulsesSettledAnswersOnItsTick(t *testing.T) {
	s := base.New(t)
	a := s.NewSession()
	a.Announce("working")
	callsign := *s.Store.GetSession(a.UUID).Callsign
	d, e := s.Store.Store.PushDecision(
		t.Context(),
		callsign,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.NoError(t, e)
	assert.NoError(
		t,
		s.Store.Store.Decide(
			t.Context(),
			d.Identifier,
			constant.InputKindChoice,
			constant.InputChannelQueue,
			"narrow",
		),
	)
	s.Store.Advance(constant.BatchQuietWindow + time.Minute)
	s.Tick()
	pending := s.Store.PendingQueue(
		a.UUID,
		"sprout: 1 decisions answered - decision_status has them",
	)
	assert.Integer(t, 1, int(pending))
}
