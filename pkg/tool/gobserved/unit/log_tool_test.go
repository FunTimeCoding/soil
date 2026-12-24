package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/basic/response"
	"github.com/funtimecoding/soil/pkg/prometheus/loki/message"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"strings"
	"testing"
)

func TestQueryLogsAnswersNewestFirstWithFields(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Log.Alfa().Messages = []*message.Message{
		message.New(
			[]string{"100000000000", `{"msg":"alfa"}`},
			map[string]string{"namespace": "bravo"},
		),
		message.New(
			[]string{"200000000000", "charlie"},
			map[string]string{"namespace": "bravo"},
		),
	}
	said := s.Tools().MustCallTool(
		constant.QueryLogs,
		map[string]any{generativeConstant.ParameterQuery: `{namespace="bravo"}`},
	)
	assert.StringContains(t, `"msg": "alfa"`, said)
	assert.StringContains(t, `"namespace": "bravo"`, said)
	assert.True(t, strings.Index(said, "charlie") < strings.Index(said, "alfa"))
	assert.StringNotContains(t, "limited", said)
	assert.Strings(t, []string{`{namespace="bravo"}`}, s.Log.Alfa().Asked)
}

func TestQueryLogsSaysLimitCutAnswer(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Log.Alfa().Messages = []*message.Message{
		message.New([]string{"100000000000", "delta"}, nil),
	}
	said := s.Tools().MustCallTool(
		constant.QueryLogs,
		map[string]any{
			generativeConstant.ParameterQuery: `{namespace="echo"}`,
			generativeConstant.ParameterLimit: 1,
		},
	)
	assert.StringContains(t, `"limited": true`, said)
}

func TestQueryLogsRefusesInvalidStart(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	said := s.Tools().MustCallToolError(
		constant.QueryLogs,
		map[string]any{
			generativeConstant.ParameterQuery: `{namespace="foxtrot"}`,
			"start":                           "golf",
		},
	)
	assert.StringContains(t, "invalid start", said)
	assert.Count(t, 0, s.Log.Alfa().Asked)
}

func TestQueryLogMetricAnswersSamples(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	r := query_result.New()
	r.ResultType = "vector"
	r.Result = []response.Result{
		{
			Metric: map[string]string{"namespace": "hotel"},
			Value:  []any{1700000000.0, "7"},
		},
	}
	s.Log.Alfa().Result = r
	said := s.Tools().MustCallTool(
		constant.QueryLogMetric,
		map[string]any{
			generativeConstant.ParameterQuery: `count_over_time({namespace="hotel"}[1h])`,
		},
	)
	assert.StringContains(t, `"value": "7"`, said)
	assert.StringContains(t, `"namespace": "hotel"`, said)
	assert.StringContains(t, `"total": 1`, said)
}

func TestLogLabelValuesPage(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Log.Alfa().Names = []string{"india", "juliett", "kilo"}
	said := s.Tools().MustCallTool(
		constant.LogLabelValues,
		map[string]any{
			"label":                            "namespace",
			generativeConstant.ParameterLimit:  1,
			generativeConstant.ParameterOffset: 1,
		},
	)
	assert.StringContains(t, `"total": 3`, said)
	assert.StringContains(t, "juliett", said)
	assert.StringNotContains(t, "india", said)
	assert.Strings(t, []string{"namespace"}, s.Log.Alfa().Asked)
}

func TestLogSeriesAnswersLabelSets(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Log.Alfa().Series = []map[string]string{{"namespace": "lima"}}
	said := s.Tools().MustCallTool(
		constant.LogSeries,
		map[string]any{"match": `{namespace=~".+"}`},
	)
	assert.StringContains(t, `"namespace": "lima"`, said)
	assert.StringContains(t, `"total": 1`, said)
}

func TestLogLabelNamesWithoutAnyAnswerEmptyList(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	said := s.Tools().MustCallTool(constant.LogLabelNames, map[string]any{})
	assert.StringContains(t, `"total": 0`, said)
}

func TestQueryLogsLimitHeldToLokiMaximum(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Tools().MustCallTool(
		constant.QueryLogs,
		map[string]any{
			generativeConstant.ParameterQuery: `{namespace="mike"}`,
			generativeConstant.ParameterLimit: 10000,
		},
	)
	assert.Integers(t, []int{5000}, s.Log.Alfa().Limits)
}

func TestQueryLogsDefaultsToHundredLines(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithLog())
	s.Tools().MustCallTool(
		constant.QueryLogs,
		map[string]any{
			generativeConstant.ParameterQuery: `{namespace="november"}`,
		},
	)
	assert.Integers(t, []int{100}, s.Log.Alfa().Limits)
}
