package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"testing"
)

func TestReconcileCountsPushedSummary(t *testing.T) {
	s := service_tester.New(t)
	s.Store.AddSession("session-1", "Ash", "Ash", "2026-09-01 10:00:00+00:00")
	s.Store.EditAlias("session-1", "ash-night")
	assert.NoError(
		t,
		s.Store.Store.UpsertSummary(
			t.Context(),
			"session-1",
			"Ash",
			"indexed the corpus",
		),
	)
	assert.Count(t, 0, s.Document.ReconcileSummaries(t.Context()))
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			s.Registry,
			"goclauded_reconciled_total",
			map[string]string{
				constant.Collection: constant.SummaryCollection,
				constant.Outcome:    constant.OutcomePushed,
			},
		),
	)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			s.Registry,
			constant.DocumentCountMetric,
			map[string]string{constant.Collection: constant.SummaryCollection},
		),
	)
}

func TestReconcileRepushesSummaryWhoseMetadataChanged(t *testing.T) {
	s := service_tester.New(t)
	s.Store.AddSession("session-1", "Ash", "Ash", "2026-09-01 10:00:00+00:00")
	s.Store.EditAlias("session-1", "ash-night")
	assert.NoError(
		t,
		s.Store.Store.UpsertSummary(
			t.Context(),
			"session-1",
			"Ash",
			"indexed the corpus",
		),
	)
	assert.Count(t, 0, s.Document.ReconcileSummaries(t.Context()))
	assert.NoError(
		t,
		s.Store.Store.Database(t.Context()).Exec(
			`UPDATE session SET start_time = '2026-09-02 10:00:00+00:00'
			WHERE identifier = 'session-1'`,
		).Error,
	)
	assert.Count(t, 0, s.Document.ReconcileSummaries(t.Context()))
	assert.Count(t, 2, s.Query.Pushed)
}

func TestReconcileLeavesCurrentSummaryAlone(t *testing.T) {
	s := service_tester.New(t)
	s.Store.AddSession("session-1", "Ash", "Ash", "2026-09-01 10:00:00+00:00")
	s.Store.EditAlias("session-1", "ash-night")
	assert.NoError(
		t,
		s.Store.Store.UpsertSummary(
			t.Context(),
			"session-1",
			"Ash",
			"indexed the corpus",
		),
	)
	assert.Count(t, 0, s.Document.ReconcileSummaries(t.Context()))
	assert.Count(t, 0, s.Document.ReconcileSummaries(t.Context()))
	assert.Count(t, 1, s.Query.Pushed)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			s.Registry,
			"goclauded_reconciled_total",
			map[string]string{
				constant.Collection: constant.SummaryCollection,
				constant.Outcome:    constant.OutcomePushed,
			},
		),
	)
	assert.Float(
		t,
		1,
		metric_tester.New(t).Sample(
			s.Registry,
			constant.DocumentCountMetric,
			map[string]string{constant.Collection: constant.SummaryCollection},
		),
	)
}
