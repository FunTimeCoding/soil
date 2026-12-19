package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/store_tester"
	"testing"
	"time"
)

func TestInputTimeTakesInjectedClock(t *testing.T) {
	s := store_tester.New(t)
	d := s.Store.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	s.Advance(time.Hour)
	s.Store.Decide(
		d.Identifier,
		constant.InputKindChoice,
		constant.InputChannelQueue,
		"narrow",
	)
	decided := s.Store.Decisions(stringsConstant.LowerAlfa)[0].InputTime
	assert.FatalNotNil(t, decided)
	assert.True(t, !decided.After(s.Clock()()))
	assert.True(t, decided.Equal(s.Clock()()))
}

func TestDismissTakesInjectedClock(t *testing.T) {
	s := store_tester.New(t)
	d := s.Store.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	s.Advance(90 * time.Minute)
	s.Store.Dismiss(d.Identifier, constant.StatePostponed)
	decided := s.Store.Decisions(stringsConstant.LowerAlfa)[0].InputTime
	assert.FatalNotNil(t, decided)
	assert.True(t, decided.Equal(s.Clock()()))
}
