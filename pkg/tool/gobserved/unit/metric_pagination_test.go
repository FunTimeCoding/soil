package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/label_result"
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/convert/metric_convert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"github.com/prometheus/common/model"
	"testing"
)

func TestQueryResultPagesVector(t *testing.T) {
	v := metric_convert.QueryResult(
		query_result.New(
			metric_tester.Vector("alfa", "bravo", "charlie"),
			nil,
			nil,
		),
		1,
		1,
	)
	assert.Integer(t, 3, v.Total)
	assert.Count(t, 1, v.Vector)
	assert.String(t, "bravo", v.Vector[0].Metric["__name__"])
}

func TestQueryResultPagesMatrixBySeries(t *testing.T) {
	m := model.Matrix{
		&model.SampleStream{Metric: model.Metric{model.JobLabel: "alfa"}},
		&model.SampleStream{Metric: model.Metric{model.JobLabel: "bravo"}},
	}
	v := metric_convert.QueryResult(query_result.New(m, nil, nil), 1, 0)
	assert.Integer(t, 2, v.Total)
	assert.Count(t, 1, v.Matrix)
	assert.String(t, "alfa", v.Matrix[0].Metric[model.JobLabel])
}

func TestQueryResultWithoutLimitWhole(t *testing.T) {
	v := metric_convert.QueryResult(
		query_result.New(metric_tester.Vector("alfa", "bravo"), nil, nil),
		0,
		0,
	)
	assert.Count(t, 2, v.Vector)
}

func TestLabelResultPagesValues(t *testing.T) {
	v := metric_convert.LabelResult(
		label_result.New([]string{"alfa", "bravo", "charlie"}, nil, nil),
		2,
		1,
	)
	assert.Integer(t, 3, v.Total)
	assert.Strings(t, []string{"bravo", "charlie"}, v.Values)
}

func TestModelContextQueryPages(t *testing.T) {
	c, m := base.New(t, base.WithClockedMetric()).Clocked()
	m.SeedResult(
		"delta",
		query_result.New(
			metric_tester.Vector("echo", "foxtrot", "golf"),
			nil,
			nil,
		),
	)
	said := c.MustCallTool(
		constant.Query,
		map[string]any{
			generativeConstant.ParameterQuery:  "delta",
			generativeConstant.ParameterLimit:  1,
			generativeConstant.ParameterOffset: 2,
		},
	)
	assert.StringContains(t, `"total": 3`, said)
	assert.StringContains(t, "golf", said)
	assert.StringNotContains(t, "echo", said)
}
