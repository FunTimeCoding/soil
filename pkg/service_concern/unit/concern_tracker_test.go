package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_tracker"
	timeConstant "github.com/funtimecoding/soil/pkg/time/constant"
	"testing"
	"time"
)

func TestTrackerUncheckedBeforeFirstRead(t *testing.T) {
	v := concern_tracker.New(
		time.Now,
		"",
		concern_tracker.WithKind("alfa", 0),
		concern_tracker.WithKind("bravo", 0, "one", "two"),
	)
	r := v.Report()
	assert.Count(t, 0, r.Concerns)
	assert.String(t, "not read yet", r.Unchecked["alfa"])
	assert.String(
		t,
		"one: not read yet, two: not read yet",
		r.Unchecked["bravo"],
	)
	assert.Strings(t, []string{"alfa", "bravo"}, v.Kinds())
	assert.False(t, v.Loaded())
	v.Put("alfa", "", nil)
	v.Put("bravo", "one", nil)
	assert.False(t, v.Loaded())
	v.Put("bravo", "two", nil)
	assert.True(t, v.Loaded())
	assert.Integer(t, 0, len(v.Report().Unchecked))
}

func TestTrackerReportsConcernOnceOldEnough(t *testing.T) {
	now := timeConstant.ClockTesterStart
	v := concern_tracker.New(
		func() time.Time { return now },
		"https://alfa.example",
		concern_tracker.WithKind("alfa", time.Hour),
	)
	v.Put(
		"alfa",
		"",
		[]*concern.Concern{concern.New("alfa", "one", "", now, "")},
	)
	now = now.Add(59 * time.Minute)
	assert.Count(t, 0, v.Report().Concerns)
	now = now.Add(time.Minute)
	r := v.Report()
	assert.Count(t, 1, r.Concerns)
	assert.String(t, "https://alfa.example", r.Page)
}

func TestTrackerReportsOldestFirstThenGivenOrder(t *testing.T) {
	start := timeConstant.ClockTesterStart
	v := concern_tracker.New(
		time.Now,
		"",
		concern_tracker.WithKind("alfa", 0),
		concern_tracker.WithKind("bravo", 0),
	)
	v.Put(
		"alfa",
		"",
		[]*concern.Concern{
			concern.New("alfa", "young", "", start.Add(time.Hour), ""),
			concern.New("alfa", "tango", "", start, ""),
			concern.New("alfa", "charlie", "", start, ""),
		},
	)
	v.Put(
		"bravo",
		"",
		[]*concern.Concern{
			concern.New("bravo", "old", "", start.Add(-time.Hour), ""),
		},
	)
	var subjects []string

	for _, c := range v.Report().Concerns {
		subjects = append(subjects, c.Subject)
	}

	assert.Strings(t, []string{"old", "tango", "charlie", "young"}, subjects)
}

func TestTrackerOutagePreservesLastConcerns(t *testing.T) {
	v := concern_tracker.New(
		time.Now,
		"",
		concern_tracker.WithKind("alfa", 0, "one", "two"),
	)
	one := []*concern.Concern{concern.New("alfa", "1", "", time.Time{}, "")}
	two := []*concern.Concern{concern.New("alfa", "2", "", time.Time{}, "")}
	v.Put("alfa", "one", one)
	v.Put("alfa", "two", two)
	v.Uncheck("alfa", "one", "refused")
	r := v.Report()
	assert.Count(t, 2, r.Concerns)
	assert.String(t, "one: refused", r.Unchecked["alfa"])
	assert.True(t, v.Loaded())
	v.Put("alfa", "one", nil)
	r = v.Report()
	assert.Count(t, 1, r.Concerns)
	assert.Integer(t, 0, len(r.Unchecked))
}

func TestTrackerPanicsOnUntrackedKind(t *testing.T) {
	assert.Panic(
		t,
		func() { concern_tracker.New(time.Now, "").Put("alfa", "", nil) },
	)
}
