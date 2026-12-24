package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/decision_store_tester"
	"testing"
	"time"
)

func TestMarkingStopsAtItsBound(t *testing.T) {
	s := decision_store_tester.New(t)
	s.Decided("first?")
	bound := s.Clock()()
	s.Advance(time.Minute)
	s.Decided("second?")
	assert.NoError(
		t,
		s.Store.MarkInputsPulsed(t.Context(), stringsConstant.LowerAlfa, bound),
	)
	assert.Count(t, 1, s.UnpulsedInputs(stringsConstant.LowerAlfa))
}
