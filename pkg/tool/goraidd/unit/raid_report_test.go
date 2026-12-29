package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/conflict"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/unit/service_tester"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestFinishedRaidGetsItsReportOnce(t *testing.T) {
	evening := time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local)
	o := service_tester.New(t)
	o.Evening(evening, true)
	s := o.Service()
	raids := o.Raids()
	assert.Count(t, 1, s.ReportSignal())
	assert.Count(t, 0, s.MakeReports(t.Context()))
	assert.Count(t, 0, s.MakeReports(t.Context()))
	assert.Integer(t, 1, o.Parser.Generations())
	assert.Count(t, 5, o.Parser.Generated[0])
	assert.True(t, o.Parser.Dates[0].Equal(evening))
	r, e := s.Raid(t.Context(), raids[0].Identifier)
	assert.NoError(t, e)
	assert.String(t, "report.html", r.Report)
}

func TestRunningRaidWaitsForItsReport(t *testing.T) {
	o := service_tester.New(t)
	o.Evening(time.Now().Add(-20*time.Minute).Truncate(time.Second), true)
	raids := o.Raids()
	assert.True(t, raids[0].Running)
	s := o.Service()
	assert.Count(t, 0, s.MakeReports(t.Context()))
	assert.Integer(t, 0, o.Parser.Generations())
	assert.True(
		t,
		conflict.Is(s.RequestReport(t.Context(), raids[0].Identifier)),
	)
}

func TestRaidWithoutItsLogsGetsNoReport(t *testing.T) {
	o := service_tester.New(t)
	o.Evening(time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local), false)
	raids := o.Raids()
	s := o.Service()
	assert.Count(t, 0, s.MakeReports(t.Context()))
	assert.Integer(t, 0, o.Parser.Generations())
	assert.True(
		t,
		conflict.Is(s.RequestReport(t.Context(), raids[0].Identifier)),
	)
}

func TestFailedReportIsKeptAndMadeOnRequest(t *testing.T) {
	o := service_tester.New(t)
	o.Evening(time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local), true)
	raids := o.Raids()
	s := o.Service()
	o.Parser.Fail(unexpected.Format("golf"))
	assert.Count(t, 1, s.MakeReports(t.Context()))
	assert.Count(t, 0, s.MakeReports(t.Context()))
	r, e := s.Raid(t.Context(), raids[0].Identifier)
	assert.NoError(t, e)
	assert.StringContains(t, "golf", r.ReportFailure)
	o.Parser.Fail(nil)
	assert.NoError(t, s.RequestReport(t.Context(), r.Identifier))
	assert.Count(t, 0, s.MakeReports(t.Context()))
	r, e = s.Raid(t.Context(), r.Identifier)
	assert.NoError(t, e)
	assert.String(t, "", r.ReportFailure)
	assert.String(t, "report.html", r.Report)
	assert.Nil(t, r.ReportRequestTime)
}

func TestReportWaitsWhileGeneratorIsAway(t *testing.T) {
	o := service_tester.New(t)
	o.Evening(time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local), true)
	raids := o.Raids()
	s := o.Service()
	o.Parser.Fail(outage_tester.RefusedDial())
	assert.Count(t, 1, s.MakeReports(t.Context()))
	r, e := s.Raid(t.Context(), raids[0].Identifier)
	assert.NoError(t, e)
	assert.String(t, "", r.ReportFailure)
	assert.String(t, "", r.Report)
}

func TestNeverTwoReportsAtOnce(t *testing.T) {
	o := service_tester.New(t)
	o.Parser.Duration = 30 * time.Millisecond
	s := o.Service()
	var group sync.WaitGroup

	for range 4 {
		group.Go(
			func() {
				assert.NoError(
					t,
					s.Generate(t.Context(), []string{"20261024-201500.zevtc"}),
				)
			},
		)
	}

	group.Wait()
	assert.Integer(t, 4, o.Parser.Generations())
	assert.False(t, o.Parser.Overlap)
}

func TestUnknownRaidIsNotFound(t *testing.T) {
	s := service_tester.New(t).Service()
	assert.True(t, not_found.Is(s.RequestReport(t.Context(), 7)))
}

func TestRaidPageLeadsFromButtonToReport(t *testing.T) {
	s := base.New(t)
	s.Evening(time.Date(2026, 10, 24, 20, 0, 0, 0, time.Local), true)
	raids := s.Raids()
	path := "/raids/1"
	status, body := s.Page(path)
	assert.Integer(t, http.StatusOK, status)
	assert.StringContains(t, "Sat 24 Oct, a", body)
	assert.StringContains(t, "Generate report", body)
	assert.Integer(t, http.StatusSeeOther, s.Press("/raids/1/report"))
	_, body = s.Page(path)
	assert.StringContains(t, "being made", body)
	assert.StringContains(t, "every 5s", body)
	assert.Count(t, 0, s.Service().MakeReports(t.Context()))
	system.WriteFile(filepath.Join(s.Output, "report.html"), []byte("r"), 0o600)
	_, body = s.Page("/raids/1/report")
	assert.StringContains(t, "/reports/report.html", body)
	assert.StringContains(t, "Generate again", body)
	_, body = s.Page(constant.ReportsPath)
	assert.StringContains(t, "Sat 24 Oct, a", body)
	assert.True(t, raids[0].Identifier == 1)
	status, _ = s.Page("/raids/9")
	assert.Integer(t, http.StatusNotFound, status)
}
