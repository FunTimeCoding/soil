package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/types/record_query"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/history_tester"
	"testing"
	"time"
)

func TestObserveOpensRecordForNewAlert(t *testing.T) {
	r := history_tester.New(t)
	o := r.Observe(
		"alfa",
		history_tester.Moment(),
		history_tester.Active("bravo"),
	)
	assert.Integer(t, 1, o.Created)
	open, e := r.Store.UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Strings(t, []string{"bravo"}, open)
}

func TestObserveKeepsOpenRecordWhileFiring(t *testing.T) {
	r := history_tester.New(t)
	r.Observe("alfa", history_tester.Moment(), history_tester.Active("bravo"))
	o := r.Observe(
		"alfa",
		history_tester.Moment().Add(time.Minute),
		history_tester.Active("bravo"),
	)
	assert.Integer(t, 0, o.Created)
	assert.Integer(t, 1, o.Total)
}

func TestObserveResolvesGoneAlert(t *testing.T) {
	r := history_tester.New(t)
	r.Observe("alfa", history_tester.Moment(), history_tester.Active("bravo"))
	later := history_tester.Moment().Add(5 * time.Minute)
	o := r.Observe("alfa", later)
	assert.Integer(t, 0, o.Firing)
	v, e := r.Store.Records(
		t.Context(),
		record_query.New().Identifiers([]uint{1}),
	)
	assert.NoError(t, e)
	assert.Count(t, 1, v)
	assert.True(t, v[0].End != nil && v[0].End.Equal(later))
}

func TestObserveSkipsSuppressedAlert(t *testing.T) {
	r := history_tester.New(t)
	a := history_tester.Active("bravo")
	a.State = "suppressed"
	o := r.Observe("alfa", history_tester.Moment(), a)
	assert.Integer(t, 0, o.Created)
}

func TestObserveKeepsInstancesApart(t *testing.T) {
	r := history_tester.New(t)
	r.Observe("alfa", history_tester.Moment(), history_tester.Active("charlie"))
	o := r.Observe("delta", history_tester.Moment())
	assert.Integer(t, 1, o.Firing)
	o = r.Observe(
		"delta",
		history_tester.Moment(),
		history_tester.Active("charlie"),
	)
	assert.Integer(t, 1, o.Created)
	assert.Integer(t, 2, o.Firing)
	o = r.Observe("delta", history_tester.Moment())
	assert.Integer(t, 1, o.Firing)
	open, e := r.Store.UnresolvedFingerprints(t.Context(), "alfa")
	assert.NoError(t, e)
	assert.Strings(t, []string{"charlie"}, open)
}

func TestObserveConcurrentlyOpensOnce(t *testing.T) {
	r := history_tester.New(t).Slowed(20 * time.Millisecond)
	r.ObserveTogether(
		8,
		"alfa",
		history_tester.Moment(),
		history_tester.Active("echo"),
	)
	n, e := r.Store.Count(t.Context())
	assert.NoError(t, e)
	assert.Integer(t, 1, n)
}

func TestObservePrunesPastRetention(t *testing.T) {
	r := history_tester.New(t)
	assert.NoError(
		t,
		r.Store.Create(
			t.Context(),
			record.Record{
				Instance:    "alfa",
				Fingerprint: "foxtrot",
				Name:        "HypervisorUnreachable",
				Start:       history_tester.Moment().AddDate(0, 0, -31),
			},
		),
	)
	o := r.Observe("alfa", history_tester.Moment())
	assert.Integer(t, 1, o.Pruned)
	assert.Integer(t, 0, o.Total)
}
