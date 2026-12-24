package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/unit/window_tester"
	"testing"
	"time"
)

func TestImpressionWindowRunsOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	_, e := s.Store().CreateImpression(
		t.Context(),
		"clocked impression",
		"tester",
		window_tester.Now().Add(-time.Hour),
	)
	assert.NoError(t, e)
	assert.StringContains(
		t,
		"clocked impression",
		s.ContextServer.Body(t, constant.ImpressionsPath),
	)
}

func TestDashboardImpressionsRunOnServiceClock(t *testing.T) {
	s := base.New(t, service_tester.WithClock(window_tester.Now))
	_, e := s.Store().CreateImpression(
		t.Context(),
		"clocked impression",
		"tester",
		window_tester.Now().Add(-time.Hour),
	)
	assert.NoError(t, e)
	assert.StringContains(
		t,
		"clocked impression",
		s.ContextServer.Body(t, constant.DashboardPath),
	)
}
