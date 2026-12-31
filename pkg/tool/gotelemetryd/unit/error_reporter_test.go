package unit

import (
	"errors"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"testing"
)

func TestReporterErrorBecomesIssue(t *testing.T) {
	o := base.New(t)
	r := o.Sending("alfa")

	for range 2 {
		r.CaptureDetail(
			fmt.Errorf("outer: %w", errors.New("inner")),
			"request",
			map[string]any{"route": "/bravo"},
		)
	}

	r.CaptureException(errors.New("other"))
	sentry.Flush(r.Hub())
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 2, issues)
	assert.String(t, "*errors.errorString: other", issues[0].Title)
	assert.Integer(t, 1, issues[0].Count)
	assert.String(t, "*fmt.wrapError: outer: inner", issues[1].Title)
	assert.Integer(t, 2, issues[1].Count)
	assert.String(t, "alfa", issues[1].Service)
	assert.String(t, "error", issues[1].Level)
	i, f := o.Issue().Issue(t.Context(), issues[1].Identifier)
	assert.NoError(t, f)
	assert.Any(
		t,
		map[string]any{"route": "/bravo"},
		i.Report.Contexts["request"],
	)
	assert.Count(t, 0, i.Report.Contexts["runtime"])
	assert.Count(t, 2, i.Report.Exceptions)
	assert.String(t, "inner", i.Report.Exceptions[1].Value)
	assert.StringContains(
		t,
		"TestReporterErrorBecomesIssue (error_reporter_test.go:",
		i.Report.Exceptions[0].Stack()[0].Text(),
	)
}

func TestReporterPanicBecomesIssue(t *testing.T) {
	o := base.New(t)
	r := o.Sending("alfa")
	func() {
		defer func() { r.Recover(recover()) }()
		panic("alfa broke")
	}()
	sentry.Flush(r.Hub())
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, issues)
	assert.StringContains(t, "alfa broke", issues[0].Title)
	assert.String(t, "fatal", issues[0].Level)
}
