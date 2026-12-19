package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	stringsConstant "github.com/funtimecoding/soil/pkg/strings/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosproutd/unit/store_tester"
	"testing"
	"time"
)

func TestPushedDecisionCarriesBothTimes(t *testing.T) {
	s := store_tester.New(t)
	s.Store.PushDecision(
		stringsConstant.LowerAlfa,
		"which entry rule?",
		"narrow",
		nil,
		nil,
	)
	v := s.Store.Decisions(stringsConstant.LowerAlfa)[0]
	assert.False(t, v.CreateTime.IsZero())
	assert.False(t, v.UpdateTime.IsZero())
}

func TestUpsertedSeedCarriesBothTimes(t *testing.T) {
	s := store_tester.New(t)
	s.Store.UpsertSeed("alfa", "alfa.md", "bravo", "charlie", time.Now())
	v := s.Store.Seeds()
	assert.Count(t, 1, v)
	assert.False(t, v[0].CreateTime.IsZero())
	assert.False(t, v[0].UpdateTime.IsZero())
}
