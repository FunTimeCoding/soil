package unit

import (
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"sync"
	"testing"
	"time"
)

func TestIssueTakesLatestOccurrence(t *testing.T) {
	now := assert.NewMinute(1)
	o := base.New(t, base.WithClock(func() time.Time { return now }))
	v := o.Issue()
	assert.NoError(t, v.Record(t.Context(), base.Report("alfa", "one", "read")))
	now = assert.NewMinute(2)
	later := base.Report("bravo", "another", "read")
	later.Level = "fatal"
	later.Version = "v2"
	assert.NoError(t, v.Record(t.Context(), later))
	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
	i, f := v.Issue(t.Context(), issues[0].Identifier)
	assert.NoError(t, f)
	assert.Integer(t, 2, i.Count)
	assert.String(t, "alfaError: another", i.Title)
	assert.String(t, "bravo", i.Service)
	assert.String(t, "fatal", i.Level)
	assert.String(t, "v2", i.Report.Version)
	assert.Time(t, assert.NewMinute(1), i.FirstTime)
	assert.Time(t, assert.NewMinute(2), i.LastTime)
}

func TestIssuesLastSeenFirst(t *testing.T) {
	now := assert.NewMinute(1)
	o := base.New(t, base.WithClock(func() time.Time { return now }))
	v := o.Issue()

	for minute, function := range []string{"read", "write", "read"} {
		now = assert.NewMinute(minute + 1)
		assert.NoError(
			t,
			v.Record(t.Context(), base.Report("alfa", function, function)),
		)
	}

	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, issues)
	assert.String(t, "alfaError: read", issues[0].Title)
}

func TestConcurrentOccurrencesAllCounted(t *testing.T) {
	v := base.New(t).Issue()
	var w sync.WaitGroup

	for range 20 {
		w.Go(
			func() {
				assert.NoError(
					t,
					v.Record(t.Context(), base.Report("alfa", "one", "read")),
				)
			},
		)
	}

	w.Wait()
	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
	assert.Integer(t, 20, issues[0].Count)
}

func TestDeletedIssueReturnsAsNew(t *testing.T) {
	v := base.New(t).Issue()

	for _, function := range []string{"read", "read", "write"} {
		assert.NoError(
			t,
			v.Record(t.Context(), base.Report("alfa", function, function)),
		)
	}

	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, issues)
	deleted := issues[1].Identifier
	assert.NoError(t, v.Delete(t.Context(), deleted))
	assert.True(t, not_found.Is(v.Delete(t.Context(), deleted)))
	rest, f := v.Issues(t.Context())
	assert.NoError(t, f)
	assert.Count(t, 1, rest)
	assert.String(t, "alfaError: write", rest[0].Title)
	assert.NoError(
		t,
		v.Record(t.Context(), base.Report("alfa", "read", "read")),
	)
	again, g := v.Issues(t.Context())
	assert.NoError(t, g)
	assert.Integer(t, 1, again[0].Count)
}

func TestIssueStoredAfterSenderLeft(t *testing.T) {
	v := base.New(t).Issue()
	x, cancel := context.WithCancel(t.Context())
	cancel()
	assert.NoError(t, v.Record(x, base.Report("alfa", "one", "read")))
	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
}

func TestIssueTitleWithoutNullByte(t *testing.T) {
	v := base.New(t).Issue()
	assert.NoError(
		t,
		v.Record(t.Context(), base.Report("alfa", "one\x00two", "read")),
	)
	issues, e := v.Issues(t.Context())
	assert.NoError(t, e)
	assert.String(t, "alfaError: onetwo", issues[0].Title)
}
