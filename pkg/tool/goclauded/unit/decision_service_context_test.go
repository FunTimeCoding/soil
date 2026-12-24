package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_queue_tester"
	"testing"
)

func TestCancelledCallerPushesNoDecision(t *testing.T) {
	s := decision_queue_tester.New(t)
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.Service.PushDecision(
		x,
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	assert.Count(t, 0, s.Decisions(stringsConstant.LowerAlfa))
	assert.ErrorIs(t, e, context.Canceled)
}
