package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/service_concern/concern_report"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/unit/service_tester"
	"github.com/prometheus/common/model"
	"testing"
	"time"
)

func TestOverviewOneCardPerKindAndService(t *testing.T) {
	s := service_tester.New(t)
	s.SeedSamples(
		constant.ConcernQuery,
		model.Metric{"job": "bravo", "instance": "b:1", "kind": "old"},
		model.Metric{"job": "bravo", "instance": "b:1", "kind": "new"},
		model.Metric{"job": "alfa", "instance": "a:1", "kind": "old"},
	)
	b := concern_report.New()
	b.Add(concern.New("old", "one", "", time.Time{}, ""))
	b.Add(concern.New("old", "two", "", time.Time{}, ""))
	b.Add(concern.New("new", "three", "", time.Time{}, ""))
	s.Concern.Seed("b:1", b)
	a := concern_report.New()
	a.Add(concern.New("old", "four", "", time.Time{}, ""))
	s.Concern.Seed("a:1", a)
	assert.Count(t, 0, s.Overview().Refresh(t.Context()))
	assert.Count(t, 2, s.Concern.Asked)
	cards := s.Overview().Board().Cards
	assert.Count(t, 3, cards)
	assert.String(t, "alfa", cards[0].Service)
	assert.String(t, "new", cards[1].Kind)
	assert.String(t, "bravo", cards[2].Service)
	assert.Count(t, 2, cards[2].Concerns)
}

func TestOverviewShowsServiceThatCouldNotBeAsked(t *testing.T) {
	s := service_tester.New(t)
	s.SeedSamples(
		constant.ConcernQuery,
		model.Metric{"job": "alfa", "instance": "a:1", "kind": "old"},
	)
	assert.Count(t, 0, s.Overview().Refresh(t.Context()))
	cards := s.Overview().Board().Cards
	assert.Count(t, 1, cards)
	assert.String(t, "old", cards[0].Kind)
	assert.StringContains(t, "could not be asked", cards[0].Reason)
}

func TestOverviewShowsKindServiceCouldNotCheck(t *testing.T) {
	s := service_tester.New(t)
	s.SeedSamples(
		constant.UncheckedQuery,
		model.Metric{"job": "alfa", "instance": "a:1", "kind": "old"},
	)
	r := concern_report.New()
	r.Uncheck("old", "upstream away")
	s.Concern.Seed("a:1", r)
	assert.Count(t, 0, s.Overview().Refresh(t.Context()))
	cards := s.Overview().Board().Cards
	assert.Count(t, 1, cards)
	assert.String(t, "could not look: upstream away", cards[0].Reason)
}

func TestOverviewShowsMissingService(t *testing.T) {
	s := service_tester.New(t)
	s.SeedSamples(constant.MissingQuery, model.Metric{"job": "alfa"})
	assert.Count(t, 0, s.Overview().Refresh(t.Context()))
	cards := s.Overview().Board().Cards
	assert.Count(t, 1, cards)
	assert.String(t, "alfa", cards[0].Service)
	assert.String(t, "not heard from", cards[0].Reason)
}

func TestOverviewKeepsLastCardsWhenPrometheusRefuses(t *testing.T) {
	s := service_tester.New(t)
	s.SeedSamples(constant.MissingQuery, model.Metric{"job": "alfa"})
	assert.Count(t, 0, s.Overview().Refresh(t.Context()))
	s.Prometheus.SeedFailure(constant.ConcernQuery, errors.New("refused"))
	assert.Count(t, 1, s.Overview().Refresh(t.Context()))
	b := s.Overview().Board()
	assert.Count(t, 1, b.Cards)
	assert.True(t, b.Read)
	assert.StringContains(t, "refused", b.Reason)
}
