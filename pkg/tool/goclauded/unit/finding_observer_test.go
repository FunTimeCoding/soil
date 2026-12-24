package unit

import (
	"context"
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/log/logger"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/finding_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/worker/finding_observer"
	"github.com/prometheus/client_golang/prometheus"
	"testing"
)

func TestFindingObserverPublishesEveryKind(t *testing.T) {
	s := service_tester.New(t)
	r := prometheus.NewRegistry()
	g := finding_observer.New(
		s.Roster.Findings,
		constant.FindingInterval,
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	r.MustRegister(g)
	g.Poll(t.Context())

	for _, kind := range constant.FindingKinds {
		assert.Float(t, 0, finding_tester.Findings(t, r, kind))
	}
}

func TestFindingObserverCountsItemsNotFindings(t *testing.T) {
	s := service_tester.New(t)

	for range 3 {
		assert.NoError(
			t,
			s.Store.Store.PushQueue(
				t.Context(),
				"",
				"Nobody",
				constant.QueueTimeout,
				"orphaned",
			),
		)
	}

	r := prometheus.NewRegistry()
	g := finding_observer.New(
		s.Roster.Findings,
		constant.FindingInterval,
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	r.MustRegister(g)
	g.Poll(t.Context())
	assert.Float(t, 3, finding_tester.Findings(t, r, constant.UnownedQueue))
}

func TestFindingObserverResetsWhenFindingResolves(t *testing.T) {
	s := service_tester.New(t)
	assert.NoError(
		t,
		s.Store.Store.PushQueue(
			t.Context(),
			"",
			"Nobody",
			constant.QueueTimeout,
			"orphaned",
		),
	)
	r := prometheus.NewRegistry()
	g := finding_observer.New(
		s.Roster.Findings,
		constant.FindingInterval,
		logger.New(t.Context()),
		memory.New(),
	)
	defer g.Close()
	r.MustRegister(g)
	g.Poll(t.Context())
	assert.Float(t, 1, finding_tester.Findings(t, r, constant.UnownedQueue))
	assert.NoError(
		t,
		s.Store.Store.DeletePendingQueue(
			t.Context(),
			"",
			"Nobody",
			constant.QueueTimeout,
		),
	)
	g.Poll(t.Context())
	assert.Float(t, 0, finding_tester.Findings(t, r, constant.UnownedQueue))
}

func TestFindingObserverReportsFailedPoll(t *testing.T) {
	m := memory.New()
	g := finding_observer.New(
		func(context.Context) ([]*finding.Finding, error) {
			return nil, errors.New("findings refused")
		},
		constant.FindingInterval,
		logger.New(t.Context()),
		m,
	)
	defer g.Close()
	g.Poll(t.Context())
	assert.Count(t, 1, m.Events())
}
