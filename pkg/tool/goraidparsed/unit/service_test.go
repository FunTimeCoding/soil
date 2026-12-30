package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/system"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/external/top_stats_program/mock_parser"
	"github.com/funtimecoding/soil/pkg/tool/goraidparsed/unit/service_tester"
	"path/filepath"
	"testing"
	"time"
)

func TestGenerateMovesReportOutUnderItsDate(t *testing.T) {
	p := mock_parser.New()
	p.SeedReport("report")
	o := service_tester.New(t, p)
	v, e := o.Service().Generate(
		t.Context(),
		[]string{service_tester.Input(t, "alfa.zevtc")},
		time.Date(2026, 1, 2, 20, 0, 0, 0, time.UTC),
	)
	assert.NoError(t, e)
	assert.String(
		t,
		filepath.Join(o.Output, "ONYX Log 2026-01-02 20-00.html"),
		v.Path,
	)
	assert.String(
		t,
		"report",
		system.MustReadFile(filepath.Dir(v.Path), filepath.Base(v.Path)),
	)
	assert.True(t, p.Workdir() != "")
	assert.False(t, system.DirectoryExists(p.Workdir()))
}

func TestTwoReportsMinuteApartBothSurvive(t *testing.T) {
	p := mock_parser.New()
	p.SeedReport("report")
	o := service_tester.New(t, p)
	s := o.Service()
	first := time.Date(2026, 1, 2, 20, 0, 0, 0, time.UTC)
	_, e := s.Generate(
		t.Context(),
		[]string{service_tester.Input(t, "foxtrot.zevtc")},
		first,
	)
	assert.NoError(t, e)
	_, f := s.Generate(
		t.Context(),
		[]string{service_tester.Input(t, "golf.zevtc")},
		first.Add(time.Minute),
	)
	assert.NoError(t, f)
	assert.True(
		t,
		system.FileExists(
			filepath.Join(o.Output, "ONYX Log 2026-01-02 20-00.html"),
		),
	)
	assert.True(
		t,
		system.FileExists(
			filepath.Join(o.Output, "ONYX Log 2026-01-02 20-01.html"),
		),
	)
}

func TestGenerateAnswersMissingInput(t *testing.T) {
	p := mock_parser.New()
	_, e := service_tester.New(t, p).Service().Generate(
		t.Context(),
		[]string{filepath.Join(t.TempDir(), "absent.zevtc")},
		time.Now(),
	)
	assert.True(t, not_found.Is(e))
	assert.Integer(t, 0, p.Calls())
}

func TestGenerateRefusesNoFiles(t *testing.T) {
	p := mock_parser.New()
	_, e := service_tester.New(t, p).Service().Generate(
		t.Context(),
		nil,
		time.Now(),
	)
	assert.True(t, validation.Is(e))
	assert.String(t, "no files to parse", e.Error())
	assert.Integer(t, 0, p.Calls())
}

func TestMissingReportFails(t *testing.T) {
	_, e := service_tester.New(t, mock_parser.New()).Service().Generate(
		t.Context(),
		[]string{service_tester.Input(t, "hotel.zevtc")},
		time.Now(),
	)
	assert.StringContains(t, "find report: no report in", e.Error())
}

func TestFailedParseNamesStep(t *testing.T) {
	failure := errors.New("bravo parse failed")
	p := mock_parser.New()
	p.Fail(p.WriteReport, failure)
	_, e := service_tester.New(t, p).Service().Generate(
		t.Context(),
		[]string{service_tester.Input(t, "bravo.zevtc")},
		time.Now(),
	)
	assert.True(t, errors.Is(e, failure))
	assert.String(t, "write report: bravo parse failed", e.Error())
}
