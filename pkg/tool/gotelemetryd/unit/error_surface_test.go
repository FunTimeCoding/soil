package unit

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/metric/metric_tester"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/unit/base"
	"net/http"
	"testing"
)

func TestErrorIssueTools(t *testing.T) {
	o := base.New(t)
	assert.NoError(
		t,
		o.Issue().Record(t.Context(), base.Report("alfa", "one", "read")),
	)
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	c := o.Tools()
	assert.StringContains(
		t,
		"alfaError: one",
		c.MustCallTool(constant.ListErrorIssues, map[string]any{}),
	)
	named := map[string]any{
		generativeConstant.ParameterIdentifier: issues[0].Identifier,
	}
	assert.StringContains(
		t,
		"example.org/alfa.read (alfa.go:3)",
		c.MustCallTool(constant.GetErrorIssue, named),
	)
	c.MustCallTool(constant.DeleteErrorIssue, named)
	assert.StringContains(
		t,
		"error issue not found",
		c.MustCallToolError(constant.GetErrorIssue, named),
	)
	assert.Count(t, 0, o.Reporter.Events())
}

func TestErrorIssuePage(t *testing.T) {
	o := base.New(t)
	assert.NoError(
		t,
		o.Issue().Record(t.Context(), base.Report("alfa", "one", "read")),
	)
	issues, e := o.Issue().Issues(t.Context())
	assert.NoError(t, e)
	o.AssertStatus(
		http.StatusOK,
		fmt.Sprintf("/error?identifier=%d", issues[0].Identifier),
	)
	o.AssertStatus(http.StatusNotFound, "/error?identifier=99")
	o.AssertStatus(http.StatusBadRequest, "/error?identifier=alfa")
}

func TestOpenIssuesCountedByService(t *testing.T) {
	o := base.New(t)
	o.Daemon().Workers()[0].Start(t.Context())

	for _, function := range []string{"read", "read", "write"} {
		assert.NoError(
			t,
			o.Issue().Record(
				t.Context(),
				base.Report("alfa", function, function),
			),
		)
	}

	assert.Float(
		t,
		2,
		metric_tester.New(t).Sample(
			o.Registry,
			constant.IssueMetric,
			map[string]string{constant.ServiceLabel: "alfa"},
		),
	)
}
