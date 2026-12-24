package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
)

func TestPushedDecisionCarriesBothTimes(t *testing.T) {
	s := decision_store_tester.New(t)
	s.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	v := s.Decisions(stringsConstant.LowerAlfa)[0]
	assert.False(t, v.CreateTime.IsZero())
	assert.False(t, v.UpdateTime.IsZero())
}
