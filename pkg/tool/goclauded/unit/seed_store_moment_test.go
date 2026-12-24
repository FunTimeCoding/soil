package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/seed_store_tester"
	"testing"
	"time"
)

func TestUpsertedSeedCarriesBothTimes(t *testing.T) {
	s := seed_store_tester.New(t)
	s.UpsertSeed("alfa", "alfa.md", "bravo", "charlie", time.Now())
	v := s.Seeds()
	assert.Count(t, 1, v)
	assert.False(t, v[0].CreateTime.IsZero())
	assert.False(t, v[0].UpdateTime.IsZero())
}
