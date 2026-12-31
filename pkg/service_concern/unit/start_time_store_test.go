package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/relational"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/service_concern/migrate"
	"github.com/funtimecoding/soil/pkg/service_concern/start_time_store"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"testing"
	"time"
)

func TestStartTimePreservedUntilSubjectGone(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := start_time_store.New(m)
	start := timeConstant.ClockTesterStart
	put := func(
		source string,
		now time.Time,
		subjects ...string,
	) map[string]time.Time {
		result, e := s.Put(t.Context(), "alfa", source, subjects, now)
		assert.NoError(t, e)

		return result
	}
	first := put("one", start, "tango", "charlie")
	assert.Integer(t, 2, len(first))
	put("two", start.Add(time.Minute), "tango")
	later := put("one", start.Add(time.Hour), "tango", "foxtrot")
	assert.Integer(t, 2, len(later))
	assert.True(t, later["tango"].Equal(start))
	assert.True(t, later["foxtrot"].Equal(start.Add(time.Hour)))
	again := put("one", start.Add(2*time.Hour), "charlie")
	assert.True(t, again["charlie"].Equal(start.Add(2*time.Hour)))
	other := put("two", start.Add(3*time.Hour), "tango")
	assert.True(t, other["tango"].Equal(start.Add(time.Minute)))
}

func TestStartTimeKindsSeparate(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := start_time_store.New(m)
	start := timeConstant.ClockTesterStart
	_, e := s.Put(t.Context(), "alfa", "", []string{"tango"}, start)
	assert.NoError(t, e)
	_, f := s.Put(t.Context(), "bravo", "", nil, start)
	assert.NoError(t, f)
	v, g := s.Put(
		t.Context(),
		"alfa",
		"",
		[]string{"tango"},
		start.Add(time.Hour),
	)
	assert.NoError(t, g)
	assert.True(t, v["tango"].Equal(start))
}

func TestCancelledPutStoresNothing(t *testing.T) {
	m := lite.NewMemory()
	t.Cleanup(func() { relational.CloseMapper(m) })
	migrate.AutoMigrate(m)
	s := start_time_store.New(m)
	start := timeConstant.ClockTesterStart
	x, cancel := context.WithCancel(t.Context())
	cancel()
	_, e := s.Put(x, "alfa", "", []string{"tango"}, start)
	assert.ErrorIs(t, e, context.Canceled)
	v, f := s.Put(
		t.Context(),
		"alfa",
		"",
		[]string{"tango"},
		start.Add(time.Hour),
	)
	assert.NoError(t, f)
	assert.True(t, v["tango"].Equal(start.Add(time.Hour)))
}
